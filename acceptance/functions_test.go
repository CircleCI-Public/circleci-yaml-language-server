package acceptance

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"go.lsp.dev/protocol"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/testing/fakes"
)

// functionDeclarationConfig declares a function on line 3.
const functionDeclarationConfig = `version: 2.1

functions:
  setup-go: github.com/circleci-functions/setup-go@v0

jobs:
  build:
    machine:
      image: ubuntu-2404:current
    steps:
      - setup-go

workflows:
  main:
    jobs:
      - build
`

// TestFunctionDeclarationCompletion completes a declared function's name and
// version, each item replacing what is written.
func TestFunctionDeclarationCompletion(t *testing.T) {
	fake := linkedProjectFake(t)
	fake.AddFunction("fn-setup-go", "github.com/circleci-functions/setup-go", "Install a Go toolchain.",
		fakes.FunctionVersion{ID: "ver-1", Version: "v0.5.3-4edeb2a", Descriptor: map[string]any{"name": "setup-go"}},
		fakes.FunctionVersion{ID: "ver-2", Version: "v0.6.0-1a2b3c4", Descriptor: map[string]any{"name": "setup-go"}},
	)

	session := start(t, fake, functionDeclarationConfig, testToken)
	session.open(t, functionDeclarationConfig)

	edits := func(t *testing.T, pos protocol.Position) map[string]protocol.TextEdit {
		t.Helper()
		list, err := session.client.Completion(session.workspace.URI(), pos)
		assert.NilError(t, err)
		assert.Assert(t, list != nil, "no completion")
		got := map[string]protocol.TextEdit{}
		for _, item := range list.Items {
			edit, ok := item.TextEdit.(*protocol.TextEdit)
			if assert.Check(t, ok, "item %q has no text edit", item.Label) {
				got[item.Label] = *edit
			}
		}
		return got
	}

	t.Run("the name is completed to a published function at its latest version", func(t *testing.T) {
		end := position(3, uint32(len("  setup-go: github.com/circleci-functions/set")))
		reference := "github.com/circleci-functions/setup-go@v0.6.0-1a2b3c4"
		got := edits(t, end)
		assert.Check(t, cmp.DeepEqual(got, map[string]protocol.TextEdit{
			reference: {Range: protocol.Range{Start: position(3, uint32(len("  setup-go: "))), End: end}, NewText: reference},
		}))
	})

	t.Run("the version is completed to the function's versions", func(t *testing.T) {
		end := position(3, uint32(len("  setup-go: github.com/circleci-functions/setup-go@v0")))
		start := position(3, end.Character-uint32(len("v0")))
		got := edits(t, end)
		assert.Check(t, cmp.DeepEqual(got, map[string]protocol.TextEdit{
			"v0.5.3-4edeb2a": {Range: protocol.Range{Start: start, End: end}, NewText: "v0.5.3-4edeb2a"},
			"v0.6.0-1a2b3c4": {Range: protocol.Range{Start: start, End: end}, NewText: "v0.6.0-1a2b3c4"},
		}))
	})
}

// functionOutputsConfig gives TestFunctionOutputs function steps to reference,
// and references to them both finished and still being written.
const functionOutputsConfig = `version: 2.1

functions:
  build: github.com/circleci-functions/build@v0.1.0

jobs:
  deploy:
    machine:
      image: ubuntu-2404:current
    steps:
      - build:
          id: image
      - run: echo ${{ steps.image.outputs.digest }}
      - run: echo ${{ steps.image.outputs.
      - build:
          id: build-image
      - run: echo ${{ steps.build-im
      - run: echo "é 🚀" ${{ steps.build-im
`

// TestFunctionOutputs completes and hovers on the references a step makes to
// the outputs of a function step before it.
func TestFunctionOutputs(t *testing.T) {
	const (
		readsDigest = "      - run: echo ${{ steps.image.outputs.digest }}"
		unfinished  = "      - run: echo ${{ steps.image.outputs."
		dashed      = "      - run: echo ${{ steps.build-im"
		dashedWide  = "      - run: echo \"é 🚀\" ${{ steps.build-im"
		digestHover = "**digest** output of **build**\n\n(string, secret): Digest of the pushed image."
	)

	fake := linkedProjectFake(t)
	fake.AddFunction("fn-build", "github.com/circleci-functions/build", "Build an image.",
		fakes.FunctionVersion{ID: "ver-build", Version: "v0.1.0", Descriptor: map[string]any{
			"name": "build",
			"outputs": []any{
				map[string]any{
					"name":        "digest",
					"type":        "string",
					"description": "Digest of the pushed image.",
					"secret":      true,
				},
				map[string]any{"name": "tags", "type": "list"},
			},
		}},
	)

	session := start(t, fake, functionOutputsConfig, testToken)
	session.open(t, functionOutputsConfig)
	document := session.workspace.URI()

	lines := strings.Split(functionOutputsConfig, "\n")
	at := func(t *testing.T, line string, column int) protocol.Position {
		t.Helper()
		i := slices.Index(lines, line)
		assert.Assert(t, i != -1, "no line %q", line)
		return position(uint32(i), uint32(len(utf16.Encode([]rune(line[:column])))))
	}

	t.Run("the id of an earlier function step is completed", func(t *testing.T) {
		list, err := session.client.Completion(document, at(t, unfinished, len("      - run: echo ${{ steps.")))
		assert.NilError(t, err)
		assert.Assert(t, list != nil, "no completion")
		labels := []string{}
		for _, item := range list.Items {
			labels = append(labels, item.Label)
		}
		assert.Check(t, cmp.DeepEqual(labels, []string{"image"}))
	})

	t.Run("the outputs of the function are completed, with their type", func(t *testing.T) {
		list, err := session.client.Completion(document, at(t, unfinished, len(unfinished)))
		assert.NilError(t, err)
		assert.Assert(t, list != nil, "no completion")
		details := map[string]string{}
		for _, item := range list.Items {
			details[item.Label], _ = item.Detail.Get()
		}
		assert.Check(t, cmp.DeepEqual(details, map[string]string{"digest": "string, secret", "tags": "list"}))
	})

	dashedLines := []struct {
		name string
		line string
	}{
		{
			name: "an id with a dash in it replaces all that is written of it",
			line: dashed,
		},
		{
			name: "an id with a dash in it is replaced after characters wider than a UTF-16 code unit",
			line: dashedWide,
		},
	}
	for _, tc := range dashedLines {
		line := tc.line
		t.Run(tc.name, func(t *testing.T) {
			list, err := session.client.Completion(document, at(t, line, len(line)))
			assert.NilError(t, err)
			assert.Assert(t, list != nil, "no completion")
			i := slices.IndexFunc(list.Items, func(item protocol.CompletionItem) bool {
				return item.Label == "build-image"
			})
			assert.Assert(t, i != -1, "no build-image")
			edit, ok := list.Items[i].TextEdit.(*protocol.TextEdit)
			assert.Assert(t, ok, "build-image has no text edit")

			units := utf16.Encode([]rune(line))
			before := string(utf16.Decode(units[:edit.Range.Start.Character]))
			after := string(utf16.Decode(units[edit.Range.End.Character:]))
			accepted := before + edit.NewText + after
			assert.Check(t, cmp.Equal(accepted, strings.TrimSuffix(line, "build-im")+"build-image.outputs."))
		})
	}

	t.Run("hovering on a reference shows the output", func(t *testing.T) {
		hover, err := session.client.Hover(document, at(t, readsDigest, len(unfinished+"dig")))
		assert.NilError(t, err)
		assert.Assert(t, hover != nil, "no hover")
		markup, ok := hover.Contents.(*protocol.MarkupContent)
		assert.Assert(t, ok, "hover contents are %T, not markup", hover.Contents)
		assert.Check(t, cmp.Equal(markup.Value, digestHover))
	})
}
