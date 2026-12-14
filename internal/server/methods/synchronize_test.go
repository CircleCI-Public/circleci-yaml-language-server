package methods

import (
	"testing"

	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/cache"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/session"
)

func TestApplyIncrementalChanges(t *testing.T) {
	document := uri.File("/repo/.circleci/config.yml")
	methods := New(t.Context(), nil, cache.New(), session.Settings{}, "")
	t.Cleanup(methods.Cache.Close)

	at := func(line, character uint32) protocol.Position {
		return protocol.Position{Line: line, Character: character}
	}
	edit := func(start, end protocol.Position, text string) protocol.TextDocumentContentChangeEvent {
		return &protocol.TextDocumentContentChangePartial{Range: protocol.Range{Start: start, End: end}, Text: text}
	}

	tests := []struct {
		name    string
		content string
		changes []protocol.TextDocumentContentChangeEvent
		want    string
	}{
		{
			name:    "an edit inside a line",
			content: "a: b\nc: d\n",
			changes: []protocol.TextDocumentContentChangeEvent{edit(at(1, 3), at(1, 4), "e")},
			want:    "a: b\nc: e\n",
		},
		{
			name:    "an edit after characters that take more bytes than code units",
			content: "a: \"🚀 é\" b\n",
			changes: []protocol.TextDocumentContentChangeEvent{edit(at(0, 10), at(0, 11), "c")},
			want:    "a: \"🚀 é\" c\n",
		},
		{
			name:    "an insertion past the end of a line is made at its end",
			content: "a: b\nc: d\n",
			changes: []protocol.TextDocumentContentChangeEvent{edit(at(0, 9), at(0, 9), "x")},
			want:    "a: bx\nc: d\n",
		},
		{
			name:    "a range that ends past the end of a line keeps the line break",
			content: "a: b\nc: d\n",
			changes: []protocol.TextDocumentContentChangeEvent{edit(at(0, 3), at(0, 9), "e")},
			want:    "a: e\nc: d\n",
		},
		{
			name:    "a range that ends past the end of a line keeps a carriage return",
			content: "a: b\r\nc: d\r\n",
			changes: []protocol.TextDocumentContentChangeEvent{edit(at(0, 3), at(0, 9), "e")},
			want:    "a: e\r\nc: d\r\n",
		},
		{
			name:    "a range across lines",
			content: "a: b\nc: d\n",
			changes: []protocol.TextDocumentContentChangeEvent{edit(at(0, 3), at(1, 3), "")},
			want:    "a: d\n",
		},
		{
			name:    "each change applies to the text the one before it left",
			content: "a: b\n",
			changes: []protocol.TextDocumentContentChangeEvent{
				edit(at(0, 3), at(0, 4), "é"),
				edit(at(0, 4), at(0, 4), "f"),
			},
			want: "a: éf\n",
		},
		{
			name:    "a whole document replaces it",
			content: "a: b\n",
			changes: []protocol.TextDocumentContentChangeEvent{
				&protocol.TextDocumentContentChangeWholeDocument{Text: "c: d\n"},
			},
			want: "c: d\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			methods.setChangeInFileCache(protocol.TextDocumentItem{URI: document, Text: tt.content})

			got := methods.applyIncrementalChanges(document, tt.changes)
			assert.Check(t, cmp.Equal(got, tt.want))
		})
	}
}
