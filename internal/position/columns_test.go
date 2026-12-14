package position

import (
	"testing"

	"go.lsp.dev/protocol"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
)

func TestColumns(t *testing.T) {
	tests := []struct {
		name    string
		content string
		line    uint32
		bytes   uint32
		utf16   uint32
	}{
		{
			name:    "ASCII text is the same in both",
			content: "steps:\n  - run: echo hi\n",
			line:    1,
			bytes:   12,
			utf16:   12,
		},
		{
			name:    "a two-byte character is one unit",
			content: "- run: echo \"é\" ${{ x }}",
			line:    0,
			bytes:   17,
			utf16:   16,
		},
		{
			name:    "three- and four-byte characters are one and two units",
			content: "- run: echo ✅🚀 done",
			line:    0,
			bytes:   20,
			utf16:   16,
		},
		{
			name:    "a line after one with other characters is unaffected by them",
			content: "# café\n- run: make\n",
			line:    1,
			bytes:   6,
			utf16:   6,
		},
		{
			name:    "the end of a line",
			content: "a: é\nb: c",
			line:    0,
			bytes:   5,
			utf16:   4,
		},
		{
			name:    "a column past the end of the line stays as far past it",
			content: "a: é\nb: c",
			line:    0,
			bytes:   7,
			utf16:   6,
		},
		{
			name:    "the end of the last line, with no line break after it",
			content: "a: b\nc: 🚀",
			line:    1,
			bytes:   7,
			utf16:   5,
		},
		{
			name:    "a line with a carriage return before its line break",
			content: "a: é\r\nb: c",
			line:    0,
			bytes:   6,
			utf16:   5,
		},
		{
			name:    "a line past the end of the document is left as it is",
			content: "a: é",
			line:    3,
			bytes:   4,
			utf16:   4,
		},
	}
	constructors := map[string]func(string) *Columns{
		"from bytes":    func(content string) *Columns { return NewColumns([]byte(content)) },
		"from a string": ColumnsOf,
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for name, newColumns := range constructors {
				t.Run(name, func(t *testing.T) {
					columns := newColumns(tt.content)
					inBytes := protocol.Position{Line: tt.line, Character: tt.bytes}
					inUTF16 := protocol.Position{Line: tt.line, Character: tt.utf16}

					assert.Check(t, cmp.Equal(columns.ToUTF16(inBytes), inUTF16), "to UTF-16")
					assert.Check(t, cmp.Equal(columns.ToBytes(inUTF16), inBytes), "to bytes")
				})
			}
		})
	}

	t.Run("only a document that isn't all ASCII converts", func(t *testing.T) {
		var unknown *Columns
		assert.Check(t, !unknown.Converts(), "unknown content")
		assert.Check(t, !NewColumns([]byte("a: x\n")).Converts(), "ASCII bytes")
		assert.Check(t, !ColumnsOf("a: x\n").Converts(), "ASCII string")
		assert.Check(t, NewColumns([]byte("a: é\n")).Converts(), "non-ASCII bytes")
		assert.Check(t, ColumnsOf("a: é\n").Converts(), "non-ASCII string")
	})

	t.Run("a column inside a character is taken to its start", func(t *testing.T) {
		columns := NewColumns([]byte("a: 🚀b"))

		t.Run("between the two units of a surrogate pair", func(t *testing.T) {
			got := columns.ToBytes(protocol.Position{Character: 4})
			assert.Check(t, cmp.Equal(got, protocol.Position{Character: 3}))
		})
		t.Run("between the bytes of a character", func(t *testing.T) {
			got := columns.ToUTF16(protocol.Position{Character: 5})
			assert.Check(t, cmp.Equal(got, protocol.Position{Character: 3}))
		})
	})

	t.Run("a range converts both of its ends", func(t *testing.T) {
		columns := NewColumns([]byte("é: x\nb: 🚀y"))
		inBytes := protocol.Range{
			Start: protocol.Position{Line: 0, Character: 2},
			End:   protocol.Position{Line: 1, Character: 7},
		}
		inUTF16 := protocol.Range{
			Start: protocol.Position{Line: 0, Character: 1},
			End:   protocol.Position{Line: 1, Character: 5},
		}

		assert.Check(t, cmp.Equal(columns.RangeToUTF16(inBytes), inUTF16))
		assert.Check(t, cmp.Equal(columns.RangeToBytes(inUTF16), inBytes))
	})

	t.Run("no columns convert nothing", func(t *testing.T) {
		var columns *Columns
		pos := protocol.Position{Line: 2, Character: 9}

		assert.Check(t, cmp.Equal(columns.ToUTF16(pos), pos))
		assert.Check(t, cmp.Equal(columns.ToBytes(pos), pos))
	})
}
