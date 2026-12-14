package methods

import (
	"os"

	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"

	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/codeaction"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/position"
)

// documentColumns converts the positions a message holds between the
// client's columns, in UTF-16 code units, and the server's, in bytes (see
// position.Columns). A message can hold positions in more than one document,
// such as a definition in another file, so each is converted with the content
// of the document it is in, read the first time it is needed.
//
// Every handler that takes a position from the client or returns one to it
// has to convert it, with this or with position.Columns. A handler that
// doesn't works for ASCII and is off by a column or more after the first
// character that isn't.
type documentColumns struct {
	methods *Methods
	read    map[uri.URI]*position.Columns
}

// columns converts positions with the content each document has now.
func (methods *Methods) columns() *documentColumns {
	return &documentColumns{methods: methods, read: map[uri.URI]*position.Columns{}}
}

// columnsWith converts positions in document with content, the text they were
// found in, which can differ from what the document holds by now.
func (methods *Methods) columnsWith(document uri.URI, content string) *documentColumns {
	columns := methods.columns()
	columns.read[document] = position.ColumnsOf(content)
	return columns
}

// of is the columns of document: of the text the client has sent for it, or
// else of the file. A document that can be read from neither is converted as
// if every column were the same in both.
func (d *documentColumns) of(document uri.URI) *position.Columns {
	if columns, ok := d.read[document]; ok {
		return columns
	}
	var columns *position.Columns
	if file := d.methods.Cache.FileCache.GetFile(document); file != nil {
		columns = position.ColumnsOf(file.TextDocument.Text)
	} else if content, err := os.ReadFile(document.FsPath()); err == nil {
		columns = position.NewColumns(content)
	}
	d.read[document] = columns
	return columns
}

func (d *documentColumns) location(location protocol.Location) protocol.Location {
	location.Range = d.of(location.URI).RangeToUTF16(location.Range)
	return location
}

func (d *documentColumns) textEdits(document uri.URI, edits []protocol.TextEdit) []protocol.TextEdit {
	columns := d.of(document)
	for i := range edits {
		edits[i].Range = columns.RangeToUTF16(edits[i].Range)
	}
	return edits
}

func (d *documentColumns) workspaceEdit(edit *protocol.WorkspaceEdit) *protocol.WorkspaceEdit {
	if edit == nil {
		return nil
	}
	for document, edits := range edit.Changes {
		edit.Changes[document] = d.textEdits(document, edits)
	}
	for _, change := range edit.DocumentChanges {
		documentEdit, ok := change.(*protocol.TextDocumentEdit)
		if !ok {
			continue
		}
		columns := d.of(documentEdit.TextDocument.URI)
		for _, element := range documentEdit.Edits {
			switch element := element.(type) {
			case *protocol.TextEdit:
				element.Range = columns.RangeToUTF16(element.Range)
			case *protocol.AnnotatedTextEdit:
				element.Range = columns.RangeToUTF16(element.Range)
			case *protocol.SnippetTextEdit:
				element.Range = columns.RangeToUTF16(element.Range)
			}
		}
	}
	return edit
}

// diagnostics converts diagnostics in document, and the fixes they carry for
// a code action to offer: a client sends them back as they were published,
// so they are converted once, here.
//
// The fixes are encoded in each diagnostic's data, and decoding and encoding
// them again costs more than all the rest, so in a document whose columns are
// the same in both encodings they are left as they are. A fix must therefore
// only edit the document its diagnostic is published for.
func (d *documentColumns) diagnostics(document uri.URI, diagnostics []protocol.Diagnostic) []protocol.Diagnostic {
	columns := d.of(document)
	for i := range diagnostics {
		diagnostics[i].Range = columns.RangeToUTF16(diagnostics[i].Range)
		for j := range diagnostics[i].RelatedInformation {
			related := &diagnostics[i].RelatedInformation[j]
			related.Location = d.location(related.Location)
		}
		if !columns.Converts() {
			continue
		}
		if actions, err := codeaction.FromData(diagnostics[i].Data); err == nil && len(actions) > 0 {
			for k := range actions {
				actions[k].Edit = d.workspaceEdit(actions[k].Edit)
				actions[k].Diagnostics = d.diagnostics(document, actions[k].Diagnostics)
			}
			diagnostics[i].Data = codeaction.Data(actions)
		}
	}
	return diagnostics
}

func (d *documentColumns) completions(document uri.URI, list protocol.CompletionList) protocol.CompletionList {
	columns := d.of(document)
	for i := range list.Items {
		item := &list.Items[i]
		switch edit := item.TextEdit.(type) {
		case *protocol.TextEdit:
			edit.Range = columns.RangeToUTF16(edit.Range)
		case *protocol.InsertReplaceEdit:
			edit.Insert = columns.RangeToUTF16(edit.Insert)
			edit.Replace = columns.RangeToUTF16(edit.Replace)
		}
		item.AdditionalTextEdits = d.textEdits(document, item.AdditionalTextEdits)
	}
	return list
}

func (d *documentColumns) documentSymbols(document uri.URI, symbols []protocol.DocumentSymbol) []protocol.DocumentSymbol {
	columns := d.of(document)
	for i := range symbols {
		symbols[i].Range = columns.RangeToUTF16(symbols[i].Range)
		symbols[i].SelectionRange = columns.RangeToUTF16(symbols[i].SelectionRange)
		symbols[i].Children = d.documentSymbols(document, symbols[i].Children)
	}
	return symbols
}

// semanticTokens converts tokens, which are written relative to the token
// before each, as the protocol encodes them.
func (d *documentColumns) semanticTokens(document uri.URI, tokens []uint32) []uint32 {
	columns := d.of(document)
	converted := make([]uint32, 0, len(tokens))
	var line, start, previousLine, previousStart uint32
	for i := 0; i+4 < len(tokens); i += 5 {
		if tokens[i] > 0 {
			start = 0
		}
		line += tokens[i]
		start += tokens[i+1]

		from := columns.ToUTF16(protocol.Position{Line: line, Character: start})
		to := columns.ToUTF16(protocol.Position{Line: line, Character: start + tokens[i+2]})
		relativeStart := from.Character
		if line == previousLine {
			relativeStart -= previousStart
		}
		converted = append(converted, line-previousLine, relativeStart, to.Character-from.Character, tokens[i+3], tokens[i+4])
		previousLine, previousStart = line, from.Character
	}
	return converted
}
