package acceptance

import (
	"strings"
	"testing"
	"unicode/utf16"

	"go.lsp.dev/protocol"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/diagnostic"
)

// wideCharactersConfig has characters that take more bytes than UTF-16 code
// units ahead of the references on one line, so a column a client counts in
// code units is well short of the same place counted in bytes.
const wideCharactersConfig = `version: 2.1

jobs:
  build:
    parameters:
      who:
        type: string
        default: world
        description: Who to greet.
    machine:
      image: ubuntu-2404:current
    steps:
      - run: echo "🚀🚀🚀🚀 café" << parameters.who >> << parameters.missing >>

workflows:
  main:
    jobs:
      - build
`

const wideLine = 12

func TestUTF16Columns(t *testing.T) {
	fake := linkedProjectFake(t)
	session := start(t, fake, wideCharactersConfig, testToken)
	document := session.workspace.URI()
	line := strings.Split(wideCharactersConfig, "\n")[wideLine]

	at := func(t *testing.T, text string) protocol.Position {
		t.Helper()
		before, _, found := strings.Cut(line, text)
		assert.Assert(t, found, "line %d has no %q", wideLine, text)
		return position(wideLine, uint32(len(utf16.Encode([]rune(before)))))
	}

	err := session.client.DidOpen(document, wideCharactersConfig)
	assert.NilError(t, err)
	diagnostics, err := session.client.WaitForDiagnostics(document)
	assert.NilError(t, err)

	t.Run("a diagnostic is where the client counts it", func(t *testing.T) {
		var ranges []protocol.Range
		for _, found := range diagnostics {
			if diagnostic.MessageText(found) == "Parameter missing is not defined" {
				ranges = append(ranges, found.Range)
			}
		}
		start := at(t, "parameters.missing")
		end := position(wideLine, start.Character+uint32(len("parameters.missing")))
		assert.Check(t, cmp.DeepEqual(ranges, []protocol.Range{{Start: start, End: end}}))
	})

	t.Run("hover reads the position as the client counts it", func(t *testing.T) {
		hover, err := session.client.Hover(document, at(t, "parameters.who"))
		assert.NilError(t, err)
		assert.Assert(t, hover != nil && hover.Contents != nil, "no hover")
		markup, ok := hover.Contents.(*protocol.MarkupContent)
		assert.Assert(t, ok, "hover contents are %T, not markup", hover.Contents)
		assert.Check(t, cmp.Contains(markup.Value, "Who to greet."))
	})

	t.Run("semantic tokens cover the text they highlight", func(t *testing.T) {
		var tokens protocol.SemanticTokens
		err := session.client.Call(protocol.MethodTextDocumentSemanticTokensFull, protocol.SemanticTokensParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: document},
		}, &tokens)
		assert.NilError(t, err)

		units := utf16.Encode([]rune(line))
		highlighted := []string{}
		var tokenLine, start uint32
		for i := 0; i+4 < len(tokens.Data); i += 5 {
			if tokens.Data[i] > 0 {
				start = 0
			}
			tokenLine += tokens.Data[i]
			start += tokens.Data[i+1]
			if tokenLine == wideLine {
				from := min(int(start), len(units))
				to := min(from+int(tokens.Data[i+2]), len(units))
				highlighted = append(highlighted, string(utf16.Decode(units[from:to])))
			}
		}
		assert.Check(t, cmp.Contains(highlighted, "<< parameters.who >>"))
		assert.Check(t, cmp.Contains(highlighted, "<< parameters.missing >>"))
	})

	t.Run("an edit lands where the client made it", func(t *testing.T) {
		end := at(t, "who >>")
		end.Character += uint32(len("who"))
		err := session.client.Edit(document, 2, protocol.Range{Start: end, End: end}, "m")
		assert.NilError(t, err)

		diagnostics, err := session.client.WaitForDiagnostics(document)
		assert.NilError(t, err)
		assert.Check(t, cmp.Contains(messages(diagnostics), "Parameter whom is not defined"))
	})
}
