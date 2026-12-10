package methods

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/cache"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/codeaction"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/session"
)

func TestDocumentColumns(t *testing.T) {
	const content = "a: 🚀 x\nb: é y\n"
	document := uri.File("/repo/.circleci/config.yml")

	methods := New(t.Context(), nil, cache.New(), session.Settings{}, "")
	t.Cleanup(methods.Cache.Close)
	methods.setChangeInFileCache(protocol.TextDocumentItem{URI: document, Text: content})

	span := func(line, from, to uint32) protocol.Range {
		return protocol.Range{
			Start: protocol.Position{Line: line, Character: from},
			End:   protocol.Position{Line: line, Character: to},
		}
	}
	xInBytes, xInUTF16 := span(0, 8, 9), span(0, 6, 7)
	yInBytes, yInUTF16 := span(1, 6, 7), span(1, 5, 6)

	t.Run("a diagnostic, and the fix it carries", func(t *testing.T) {
		fix := codeaction.TextEdit("Fix", document, []protocol.TextEdit{{Range: yInBytes, NewText: "z"}}, true)
		diagnostics := methods.columns().diagnostics(document, []protocol.Diagnostic{{
			Range: xInBytes,
			RelatedInformation: []protocol.DiagnosticRelatedInformation{{
				Location: protocol.Location{URI: document, Range: yInBytes},
			}},
			Data: codeaction.Data([]protocol.CodeAction{fix}),
		}})
		assert.Assert(t, cmp.Len(diagnostics, 1))

		got := diagnostics[0]
		assert.Check(t, cmp.Equal(got.Range, xInUTF16))
		assert.Check(t, cmp.Equal(got.RelatedInformation[0].Location.Range, yInUTF16))

		actions, err := codeaction.FromData(got.Data)
		assert.NilError(t, err)
		assert.Assert(t, cmp.Len(actions, 1))
		assert.Check(t, cmp.DeepEqual(actions[0].Edit.Changes[document], []protocol.TextEdit{{Range: yInUTF16, NewText: "z"}}))
	})

	t.Run("the fixes in an ASCII document are left as they were encoded", func(t *testing.T) {
		const ascii = "a: x\n"
		asciiDocument := uri.File("/repo/.circleci/ascii.yml")
		inBytes := span(0, 3, 4)
		// Indented, so that decoding and encoding them again would show.
		encoded, err := json.MarshalIndent([]protocol.CodeAction{
			codeaction.TextEdit("Fix", asciiDocument, []protocol.TextEdit{{Range: inBytes, NewText: "z"}}, true),
		}, "", "  ")
		assert.NilError(t, err)
		data := protocol.LSPAny(encoded)

		diagnostics := methods.columnsWith(asciiDocument, ascii).diagnostics(asciiDocument, []protocol.Diagnostic{{
			Range: inBytes,
			Data:  data,
		}})
		assert.Assert(t, cmp.Len(diagnostics, 1))
		assert.Check(t, cmp.Equal(diagnostics[0].Range, inBytes))
		assert.Check(t, cmp.Equal(string(diagnostics[0].Data), string(data)))
	})

	t.Run("a diagnostic with data that isn't fixes keeps it", func(t *testing.T) {
		diagnostics := methods.columns().diagnostics(document, []protocol.Diagnostic{{
			Range: xInBytes,
			Data:  protocol.LSPAny(`{"other":true}`),
		}})
		assert.Assert(t, cmp.Len(diagnostics, 1))
		assert.Check(t, cmp.Equal(string(diagnostics[0].Data), `{"other":true}`))
	})

	t.Run("a workspace edit's changes and document changes", func(t *testing.T) {
		edit := methods.columns().workspaceEdit(&protocol.WorkspaceEdit{
			Changes: map[uri.URI][]protocol.TextEdit{document: {{Range: xInBytes}}},
			DocumentChanges: []protocol.DocumentChange{&protocol.TextDocumentEdit{
				TextDocument: protocol.OptionalVersionedTextDocumentIdentifier{
					TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: document},
				},
				Edits: []protocol.TextDocumentEditElement{&protocol.TextEdit{Range: yInBytes}},
			}},
		})

		assert.Check(t, cmp.Equal(edit.Changes[document][0].Range, xInUTF16))
		documentEdit := edit.DocumentChanges[0].(*protocol.TextDocumentEdit)
		assert.Check(t, cmp.Equal(documentEdit.Edits[0].(*protocol.TextEdit).Range, yInUTF16))
	})

	t.Run("a completion's edits", func(t *testing.T) {
		list := methods.columns().completions(document, protocol.CompletionList{Items: []protocol.CompletionItem{
			{
				TextEdit:            &protocol.TextEdit{Range: xInBytes},
				AdditionalTextEdits: []protocol.TextEdit{{Range: yInBytes}},
			},
			{
				TextEdit: &protocol.InsertReplaceEdit{Insert: xInBytes, Replace: yInBytes},
			},
		}})

		assert.Check(t, cmp.Equal(list.Items[0].TextEdit.(*protocol.TextEdit).Range, xInUTF16))
		assert.Check(t, cmp.Equal(list.Items[0].AdditionalTextEdits[0].Range, yInUTF16))
		insertReplace := list.Items[1].TextEdit.(*protocol.InsertReplaceEdit)
		assert.Check(t, cmp.Equal(insertReplace.Insert, xInUTF16))
		assert.Check(t, cmp.Equal(insertReplace.Replace, yInUTF16))
	})

	t.Run("a document symbol and its children", func(t *testing.T) {
		symbols := methods.columns().documentSymbols(document, []protocol.DocumentSymbol{{
			Range:          xInBytes,
			SelectionRange: xInBytes,
			Children:       []protocol.DocumentSymbol{{Range: yInBytes, SelectionRange: yInBytes}},
		}})

		assert.Check(t, cmp.Equal(symbols[0].SelectionRange, xInUTF16))
		assert.Check(t, cmp.Equal(symbols[0].Children[0].Range, yInUTF16))
	})

	t.Run("semantic tokens, relative to the token before each", func(t *testing.T) {
		tokens := methods.columns().semanticTokens(document, []uint32{
			0, 0, 1, 1, 0,
			0, 8, 1, 2, 0,
			1, 6, 1, 3, 1,
		})

		assert.Check(t, cmp.DeepEqual(tokens, []uint32{
			0, 0, 1, 1, 0,
			0, 6, 1, 2, 0,
			1, 5, 1, 3, 1,
		}))
	})

	t.Run("a location in a file the client hasn't opened is read from disk", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "other.yml")
		err := os.WriteFile(path, []byte(content), 0o600)
		assert.NilError(t, err)

		location := methods.columns().location(protocol.Location{URI: uri.File(path), Range: xInBytes})
		assert.Check(t, cmp.Equal(location.Range, xInUTF16))
	})

	t.Run("a location in a document that can't be read is left as it is", func(t *testing.T) {
		missing := uri.File(filepath.Join(t.TempDir(), "missing.yml"))

		location := methods.columns().location(protocol.Location{URI: missing, Range: xInBytes})
		assert.Check(t, cmp.Equal(location.Range, xInBytes))
	})

	t.Run("positions found in an older version are converted with its text", func(t *testing.T) {
		older := "a: x\n"
		diagnostics := methods.columnsWith(document, older).diagnostics(document, []protocol.Diagnostic{{Range: span(0, 3, 4)}})
		assert.Check(t, cmp.Equal(diagnostics[0].Range, span(0, 3, 4)))
	})
}
