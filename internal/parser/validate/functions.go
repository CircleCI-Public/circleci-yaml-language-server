package validate

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.lsp.dev/protocol"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"

	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/ast"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/client/circleci"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/codeaction"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/diagnostic"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/paramref"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/stepoutputs"
)

// These follow the compiler's config_compilation/functions.clj, and its
// messages are reused so that the editor and the pipeline say the same thing.
var (
	functionIDPattern               = regexp.MustCompile(`^[a-z][a-z\d_-]*$`)
	functionReferencePathPattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*\.[a-z]{2,}(/[A-Za-z0-9._-]+){2,}$`)
	functionReferenceVersionPattern = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	functionRerunSecondsPattern     = regexp.MustCompile(`^([1-9][0-9]*)s$`)
	functionRerunMinutesPattern     = regexp.MustCompile(`^([1-9]|10)m$`)
)

// functionStepOptions are the keys a function step takes beside `with`.
var functionStepOptions = []string{"id", "max_auto_reruns", "auto_rerun_delay"}

const functionReferenceExample = "github.com/circleci-functions/setup-go@v0.1.0-abc1234"

// Steps a function alias can't share a name with. The macro steps are
// included, as the compiler includes them.
var functionReservedStepNames = []string{
	"run", "checkout", "setup_remote_docker", "save_cache", "restore_cache",
	"deploy", "store_artifacts", "store_test_results", "persist_to_workspace",
	"attach_workspace", "add_ssh_keys", "install_signing_bundle",
	"when", "unless", "steps", "with_tool_cache",
}

// functionStep is a step that runs a declared function.
type functionStep struct {
	step     ast.NamedStep
	function ast.Function
	// command is what the step names after a `/`, if anything.
	command string
	// context names the job or command the step is in, for messages.
	context string
}

func (step functionStep) where() string {
	return fmt.Sprintf("function step '%s' in %s", step.step.Name, step.context)
}

// ValidateFunctions checks the steps that run a declared function, and the
// declarations they use. A declaration nothing uses isn't checked, as the
// compiler doesn't check it.
func (val Validate) ValidateFunctions(ctx context.Context) {
	if len(val.Doc.Functions) == 0 {
		return
	}

	val.validateFunctionAliases()

	var steps []functionStep
	for _, job := range val.Doc.Jobs {
		steps = append(steps, val.functionSteps(job.Steps, fmt.Sprintf("job '%s'", job.Name))...)
	}
	for _, command := range val.Doc.Commands {
		steps = append(steps, val.functionSteps(command.Steps, fmt.Sprintf("command '%s'", command.Name))...)
	}

	ids := map[string]map[string]int{}
	for _, step := range steps {
		val.validateFunctionCommand(step.step, step.where(), step.command)
		if id, ok := val.validateFunctionStepBody(step.step, step.where()); ok {
			if ids[step.context] == nil {
				ids[step.context] = map[string]int{}
			}
			ids[step.context][id]++
		}
	}
	val.validateUniqueFunctionIDs(steps, ids)
	val.validateUniqueExpandedFunctionIDs(ids)

	descriptors := map[string]*circleci.FunctionDescriptor{}
	for _, step := range steps {
		alias := step.function.Alias
		if _, checked := descriptors[alias]; checked {
			continue
		}

		descriptors[alias] = nil
		if val.validateFunctionReference(step.function) {
			descriptors[alias] = val.validateFunctionPublished(ctx, step.function)
		}
	}

	for _, step := range steps {
		if descriptor := descriptors[step.function.Alias]; descriptor != nil {
			val.validateFunctionStepAgainst(step, descriptor)
		}
	}
}

func (val Validate) functionSteps(steps []ast.Step, context string) []functionStep {
	var found []functionStep
	for _, step := range steps {
		namedStep, ok := step.(ast.NamedStep)
		if !ok {
			continue
		}

		if function, command, ok := val.Doc.FunctionForStep(namedStep.Name); ok {
			found = append(found, functionStep{step: namedStep, function: function, command: command, context: context})
		}
	}
	return found
}

func (val Validate) validateFunctionAliases() {
	for _, function := range val.Doc.Functions {
		var clashes []string
		if _, ok := val.Doc.Orbs[function.Alias]; ok {
			clashes = append(clashes, "an orb")
		}
		if _, ok := val.Doc.Commands[function.Alias]; ok {
			clashes = append(clashes, "a command")
		}
		if slices.Contains(functionReservedStepNames, function.Alias) {
			clashes = append(clashes, "a built-in step")
		}

		for _, clash := range clashes {
			val.addDiagnostic(diagnostic.Error(
				function.AliasRange,
				fmt.Sprintf("Function name '%s' is also %s. Rename one of them.", function.Alias, clash),
			))
		}
	}
}

func (val Validate) validateUniqueFunctionIDs(steps []functionStep, ids map[string]map[string]int) {
	for _, step := range steps {
		id, ok := step.step.Parameters["id"]
		if !ok {
			continue
		}

		value := fmt.Sprint(id.Value)
		if ids[step.context][value] < 2 {
			continue
		}

		var duplicates []string
		for other, count := range ids[step.context] {
			if count > 1 {
				duplicates = append(duplicates, other)
			}
		}
		sort.Strings(duplicates)

		val.addDiagnostic(diagnostic.Error(
			id.Range,
			fmt.Sprintf("The %s has more than one function step with id: %s", step.context, strings.Join(duplicates, ", ")),
		))
	}
}

// validateUniqueExpandedFunctionIDs checks the function step ids of each job
// once the commands it runs are expanded into it, as the compiler does: a
// command's step can share an id with the job's own, or with itself when the
// job runs the command twice. An id already reported as repeated within one
// job or command isn't reported again.
func (val Validate) validateUniqueExpandedFunctionIDs(ids map[string]map[string]int) {
	for _, job := range val.Doc.Jobs {
		counts := map[string]int{}
		reported := map[string]bool{}
		val.countFunctionIDs(job.Steps, fmt.Sprintf("job '%s'", job.Name), ids, counts, reported, map[string]bool{})

		var duplicates []string
		for id, count := range counts {
			if count > 1 && !reported[id] {
				duplicates = append(duplicates, id)
			}
		}
		if len(duplicates) == 0 {
			continue
		}
		sort.Strings(duplicates)

		val.addDiagnostic(diagnostic.Error(
			job.NameRange,
			fmt.Sprintf("The job '%s' has more than one function step with id: %s", job.Name, strings.Join(duplicates, ", ")),
		))
	}
}

// countFunctionIDs counts the ids of the function steps among steps, and
// among those of the commands they run, in turn. reported collects the ids
// that repeat within one of those jobs or commands on its own.
func (val Validate) countFunctionIDs(steps []ast.Step, context string, ids map[string]map[string]int, counts map[string]int, reported, expanding map[string]bool) {
	for id, count := range ids[context] {
		if count > 1 {
			reported[id] = true
		}
	}

	for _, step := range steps {
		named, ok := step.(ast.NamedStep)
		if !ok {
			continue
		}

		if _, _, isFunction := val.Doc.FunctionForStep(named.Name); isFunction {
			// An invalid id is reported as such, not counted.
			if id, ok := named.Parameters["id"].Value.(string); ok && functionIDPattern.MatchString(id) {
				counts[id]++
			}
			continue
		}

		// A command that runs itself is reported elsewhere; expanding it
		// again would never end.
		command, ok := val.Doc.Commands[named.Name]
		if !ok || expanding[command.Name] {
			continue
		}
		expanding[command.Name] = true
		val.countFunctionIDs(command.Steps, fmt.Sprintf("command '%s'", command.Name), ids, counts, reported, expanding)
		delete(expanding, command.Name)
	}
}

func (val Validate) validateFunctionCommand(step ast.NamedStep, where, command string) {
	switch {
	case strings.HasSuffix(step.Name, "/") && command == "":
		val.addDiagnostic(diagnostic.Error(
			step.Range,
			fmt.Sprintf("The %s has a trailing '/' with no command name.", where),
		))
	case strings.Contains(command, "/"):
		val.addDiagnostic(diagnostic.Error(
			step.Range,
			fmt.Sprintf("The %s names more than one command. A step runs the function or one of its commands, and nothing deeper.", where),
		))
	}
}

// validateFunctionStepBody checks the step's body, and returns its id if it
// has a valid one.
func (val Validate) validateFunctionStepBody(step ast.NamedStep, where string) (string, bool) {
	var unexpected []string
	for key := range step.Parameters {
		if key != "with" && !slices.Contains(functionStepOptions, key) {
			unexpected = append(unexpected, key)
		}
	}
	if len(unexpected) > 0 {
		sort.Strings(unexpected)
		val.addDiagnostic(diagnostic.Error(
			step.Range,
			fmt.Sprintf("Unexpected key(s) in %s: %s. Pass arguments under `with`.", where, strings.Join(unexpected, ", ")),
		))
	}

	if with, ok := step.Parameters["with"]; ok {
		val.validateFunctionArguments(with, where)
	}
	val.validateFunctionReruns(step, where)

	id, ok := step.Parameters["id"]
	if !ok {
		return "", false
	}

	value, isString := id.Value.(string)
	if id.Type != "string" || !isString || !functionIDPattern.MatchString(value) {
		val.addDiagnostic(diagnostic.Error(
			id.Range,
			fmt.Sprintf("The %s has an invalid id: %s", where, formatFunctionValue(id)),
		))
		return "", false
	}

	return value, true
}

// validateFunctionReruns checks max_auto_reruns and auto_rerun_delay. A
// templated value is checked once its parameters are replaced.
func (val Validate) validateFunctionReruns(step ast.NamedStep, where string) {
	reruns, hasReruns := step.Parameters["max_auto_reruns"]
	if hasReruns && !isTemplatedValue(reruns) {
		if n, ok := reruns.Value.(int); reruns.Type != "integer" || !ok || n < 1 || n > 5 {
			val.addDiagnostic(diagnostic.Error(
				reruns.ValueRange,
				fmt.Sprintf("`max_auto_reruns` in the %s must be a whole number from 1 to 5.", where),
			))
		}
	}

	delay, ok := step.Parameters["auto_rerun_delay"]
	if !ok {
		return
	}
	if !hasReruns {
		val.addDiagnostic(diagnostic.Error(
			delay.ValueRange,
			fmt.Sprintf("`auto_rerun_delay` in the %s needs `max_auto_reruns`.", where),
		))
	}
	if !isTemplatedValue(delay) && !isRerunDelay(delay) {
		val.addDiagnostic(diagnostic.Error(
			delay.ValueRange,
			fmt.Sprintf("`auto_rerun_delay` in the %s must be from 1s to 10m, in seconds (30s) or minutes (5m).", where),
		))
	}
}

func isTemplatedValue(value ast.ParameterValue) bool {
	s, ok := value.Value.(string)
	return value.Type == "string" && ok && strings.Contains(s, "<<")
}

func isRerunDelay(delay ast.ParameterValue) bool {
	value, ok := delay.Value.(string)
	if delay.Type != "string" || !ok {
		return false
	}
	if functionRerunMinutesPattern.MatchString(value) {
		return true
	}
	match := functionRerunSecondsPattern.FindStringSubmatch(value)
	if match == nil {
		return false
	}
	seconds, err := strconv.Atoi(match[1])
	return err == nil && seconds <= 600
}

func (val Validate) validateFunctionArguments(with ast.ParameterValue, where string) {
	switch with.Type {
	case "map":
	case "":
		// A flow mapping, which the parser doesn't read.
		return
	default:
		val.addDiagnostic(diagnostic.Error(
			with.Range,
			fmt.Sprintf("`with` in the %s must be a map.", where),
		))
		return
	}

	arguments, _ := with.Value.(map[string]ast.ParameterValue)

	// Arguments are passed to a binary, so each has to be a single value.
	var nested []string
	for name, argument := range arguments {
		switch argument.Type {
		case "map", "enum", "steps":
			nested = append(nested, name)
		}
	}
	if len(nested) == 0 {
		return
	}

	sort.Strings(nested)
	val.addDiagnostic(diagnostic.Error(
		with.Range,
		fmt.Sprintf("Argument(s) in the %s must be a single value, not a list or map: %s", where, strings.Join(nested, ", ")),
	))
}

// validateFunctionReference checks the form of a declaration, and reports
// whether it is well formed.
func (val Validate) validateFunctionReference(function ast.Function) bool {
	rng := function.ReferenceRange
	if !function.IsString {
		rng = function.Range
	}

	report := func(detail string) {
		val.addDiagnostic(diagnostic.Error(rng, fmt.Sprintf("Function '%s' %s", function.Alias, detail)))
	}

	if !function.IsString {
		report(fmt.Sprintf("must be a string, for example %s", functionReferenceExample))
		return false
	}

	path, version, found := strings.Cut(function.Reference, "@")
	if !found {
		report(fmt.Sprintf("is missing an '@version' suffix, which pins the release: %s", functionReferenceExample))
		return false
	}

	if !functionReferencePathPattern.MatchString(path) {
		report(fmt.Sprintf("has an invalid path: %q. Expected host.tld/org/name, as in %s", path, functionReferenceExample))
		return false
	}

	if !functionReferenceVersionPattern.MatchString(version) {
		report(fmt.Sprintf("has an invalid version: %q. Expected a semver tag led by 'v', as in v0.1.0 or v0.1.0-abc1234", version))
		return false
	}

	return true
}

// The catalog is checked with warnings: the compiler doesn't consult it, and
// a step that disagrees with it fails only when the job runs.

// validateFunctionPublished checks a declaration against the functions
// catalog, and returns the descriptor of the version it pins, if it is found.
func (val Validate) validateFunctionPublished(ctx context.Context, function ast.Function) *circleci.FunctionDescriptor {
	published, descriptor, err := val.Doc.LookUpFunction(ctx, function, val.Cache)
	if err != nil {
		return nil
	}

	path, version, _ := strings.Cut(function.Reference, "@")
	switch {
	case published == nil:
		val.addDiagnostic(diagnostic.Warning(
			function.ReferenceRange,
			fmt.Sprintf("No function %s is published.", path),
		))
	case descriptor == nil:
		val.addDiagnostic(diagnostic.Warning(
			function.ReferenceRange,
			fmt.Sprintf("Function %s has no version %s. The latest is %s.", path, version, published.LatestVersion),
		))
	default:
		val.hintFunctionUpgrade(function, published)
	}

	return descriptor
}

// hintFunctionUpgrade tells of a newer version of a function than the one a
// declaration pins, as for an orb: a newer patch is a warning, and a newer
// minor or major version is information. Each comes with a code action to
// update the declaration to it.
func (val Validate) hintFunctionUpgrade(function ast.Function, published *circleci.FunctionPackage) {
	path, pin, _ := strings.Cut(function.Reference, "@")

	patch := pin
	for _, candidate := range published.Versions {
		if module.IsPseudoVersion(candidate.Version) {
			continue
		}
		if semver.MajorMinor(candidate.Version) == semver.MajorMinor(pin) && newerVersion(candidate.Version, patch) {
			patch = candidate.Version
		}
	}
	latest := published.LatestVersion

	var message string
	var severity protocol.DiagnosticSeverity
	switch {
	case newerVersion(patch, pin):
		message = fmt.Sprintf("A newer patch of %s is published: %s.", path, patch)
		if newerVersion(latest, patch) {
			message += fmt.Sprintf(" The latest is %s.", latest)
		}
		severity = protocol.DiagnosticSeverityWarning
	case newerVersion(latest, pin):
		message = fmt.Sprintf("A newer version of %s is published: %s.", path, latest)
		severity = protocol.DiagnosticSeverityInformation
	default:
		return
	}

	var actions []protocol.CodeAction
	for _, version := range slices.Compact([]string{patch, latest}) {
		if newerVersion(version, pin) {
			actions = append(actions, codeaction.TextEdit(
				"Update to "+version,
				val.Doc.URI,
				[]protocol.TextEdit{{Range: function.ReferenceRange, NewText: path + "@" + version}},
				false,
			))
		}
	}

	val.addDiagnostic(diagnostic.New(function.ReferenceRange, severity, message, actions))
}

// newerVersion reports whether a function version is newer than another, by
// their major, minor and patch. What follows them is the commit a version was
// built from, which doesn't order them.
func newerVersion(version, than string) bool {
	return semver.Compare(semverCore(version), semverCore(than)) > 0
}

// validateFunctionStepAgainst checks a step against the descriptor of the
// function version it runs: the command it names, and the flags it passes
// under `with`.
func (val Validate) validateFunctionStepAgainst(step functionStep, descriptor *circleci.FunctionDescriptor) {
	if strings.Contains(step.command, "/") {
		return
	}
	flags, ok := descriptor.StepFlags(step.command)
	if !ok {
		val.addDiagnostic(diagnostic.Warning(
			step.step.Range,
			fmt.Sprintf("Function %s %s has no command %s.", step.function.Alias, descriptor.Version, step.command),
		))
		return
	}

	with, ok := step.step.Parameters["with"]
	if !ok || with.Type != "map" {
		return
	}
	arguments, _ := with.Value.(map[string]ast.ParameterValue)

	for name, argument := range arguments {
		index := slices.IndexFunc(flags, func(flag circleci.FunctionFlag) bool { return flag.Name == name })
		if index == -1 {
			message := fmt.Sprintf("%s %s takes no flag %s.", step.step.Name, descriptor.Version, name)
			if slices.Contains(functionStepOptions, name) {
				message = fmt.Sprintf("'%s' is a step option, not an argument. Put it beside `with`, not under it.", name)
			}
			val.addDiagnostic(diagnostic.Warning(argument.Range, message))
			continue
		}

		switch kind := flags[index].Type; {
		case kind == "bool" && !isBooleanArgument(argument):
			val.addDiagnostic(diagnostic.Warning(
				argument.Range,
				fmt.Sprintf("Flag %s of %s takes true or false.", name, step.step.Name),
			))
		case isNumericKind(kind) && !isNumericArgument(argument, kind):
			val.addDiagnostic(diagnostic.Warning(
				argument.Range,
				fmt.Sprintf("Flag %s of %s takes a number.", name, step.step.Name),
			))
		}
	}
}

// isNumericKind says whether a flag's type, a Go kind, is a number.
func isNumericKind(kind string) bool {
	return strings.HasPrefix(kind, "int") || strings.HasPrefix(kind, "uint") || strings.HasPrefix(kind, "float")
}

func isNumericArgument(argument ast.ParameterValue, kind string) bool {
	switch argument.Type {
	case "integer":
		return true
	case "string":
		value := strings.Trim(fmt.Sprint(argument.Value), `"'`)
		if isReference, _ := paramref.IsPartiallyReferenced(value); isReference || stepoutputs.Contains(value) {
			return true
		}
		if strings.HasPrefix(kind, "float") {
			_, err := strconv.ParseFloat(value, 64)
			return err == nil
		}
		_, err := strconv.ParseInt(value, 10, 64)
		return err == nil
	}
	return false
}

func isBooleanArgument(argument ast.ParameterValue) bool {
	switch argument.Type {
	case "boolean":
		return true
	case "string":
		value := fmt.Sprint(argument.Value)
		isReference, _ := paramref.IsPartiallyReferenced(value)
		return isReference || stepoutputs.Contains(value) || value == "true" || value == "false"
	}
	return false
}

func formatFunctionValue(value ast.ParameterValue) string {
	if value.Type == "string" {
		return fmt.Sprintf("%q", fmt.Sprint(value.Value))
	}
	return fmt.Sprint(value.Value)
}
