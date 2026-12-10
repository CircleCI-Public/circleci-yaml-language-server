package complete

import (
	"bytes"
	"context"
	"regexp"
	"slices"

	"go.lsp.dev/protocol"

	yamlparser "github.com/CircleCI-Public/circleci-yaml-language-server/internal/parser"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/position"
)

var (
	stepIDBeingWritten     = regexp.MustCompile(`\$\{\{\s*steps\.([A-Za-z0-9_-]*)$`)
	stepOutputBeingWritten = regexp.MustCompile(`\$\{\{\s*steps\.([A-Za-z][A-Za-z0-9_-]*)\.outputs\.([A-Za-z0-9_-]*)$`)
	referenceClosing       = regexp.MustCompile(`^[A-Za-z0-9_-]*(\[\d*\])?\s*\}\}`)
	referenceContinuing    = regexp.MustCompile(`^[A-Za-z0-9_-]*\.outputs\.`)
	restOfName             = regexp.MustCompile(`^[A-Za-z0-9_-]*`)
)

// completeStepOutputs offers, in a reference being written to a step's
// output, the ids of the function steps before the step and, after
// `outputs.`, the outputs of the function the id names. It says whether the
// cursor is in such a reference, where a step reads outputs.
//
// An id is followed by `.outputs.`, and an output name by ` }}`, unless what
// follows the cursor already has them past the rest of the name. A `}}` that
// closes something else, such as a template further along, doesn't count.
func (ch *CompletionHandler) completeStepOutputs(ctx context.Context) bool {
	line := ch.lineBeforeCursor()
	outputMatch := stepOutputBeingWritten.FindSubmatch(line)
	idMatch := stepIDBeingWritten.FindSubmatch(line)
	if outputMatch == nil && idMatch == nil {
		return false
	}

	steps, ok := ch.Doc.OutputStepsAt(ch.Params.Position)
	if !ok {
		return false
	}

	after := ch.lineAfterCursor()
	if idMatch != nil {
		name := nameAround(ch.Params.Position, idMatch[1], after)
		continued := ".outputs."
		if referenceContinuing.Match(after) {
			continued = ""
		}
		for _, step := range steps {
			ch.Items = append(ch.Items, protocol.CompletionItem{
				Label:    step.ID,
				Kind:     protocol.CompletionItemKindVariable,
				Detail:   protocol.NewOptional(step.Step.Name),
				TextEdit: &protocol.TextEdit{Range: name, NewText: step.ID + continued},
			})
		}
		return true
	}

	i := slices.IndexFunc(steps, func(step yamlparser.OutputStep) bool { return step.ID == string(outputMatch[1]) })
	if i == -1 {
		return true
	}
	_, descriptor, err := ch.Doc.LookUpFunction(ctx, steps[i].Function, ch.Cache)
	if err != nil || descriptor == nil {
		return true
	}

	closed := referenceClosing.Match(after)
	name := nameAround(ch.Params.Position, outputMatch[2], after)
	for _, output := range descriptor.DeclaredOutputs() {
		insert := output.Name
		if !closed {
			insert += " }}"
		}
		detail := output.Type
		if output.Secret {
			detail += ", secret"
		}
		item := protocol.CompletionItem{
			Label:    output.Name,
			Kind:     protocol.CompletionItemKindVariable,
			Detail:   protocol.NewOptional(detail),
			TextEdit: &protocol.TextEdit{Range: name, NewText: insert},
		}
		if output.Description != "" {
			item.Documentation = &protocol.MarkupContent{Kind: protocol.MarkupKindMarkdown, Value: output.Description}
		}
		ch.Items = append(ch.Items, item)
	}
	return true
}

// lineAfterCursor is the text of the cursor's line after the cursor.
func (ch *CompletionHandler) lineAfterCursor() []byte {
	rest := ch.Doc.Content[position.ToIndex(ch.Params.Position, ch.Doc.Content):]
	if lineEnd := bytes.IndexByte(rest, '\n'); lineEnd != -1 {
		rest = rest[:lineEnd]
	}
	return rest
}

// nameAround is the range of the id or output name the cursor is in: written,
// what is written of it before the cursor, and the rest of it after. An item
// replaces the whole name, as a client left to choose would take a `-` in it
// to end a word and replace only part of it.
func nameAround(pos protocol.Position, written, after []byte) protocol.Range {
	name := writtenBefore(pos, string(written))
	name.End.Character += uint32(len(restOfName.Find(after)))
	return name
}
