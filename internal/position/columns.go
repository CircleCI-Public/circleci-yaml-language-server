package position

import (
	"unicode/utf16"
	"unicode/utf8"

	"go.lsp.dev/protocol"
)

// Columns converts positions in one document between the client's columns,
// which count UTF-16 code units as the protocol does, and the server's, which
// count bytes. Everything inside the server works in bytes, as the parser and
// the regular expressions it uses do, so a position is converted only as it
// crosses into or out of the server.
//
// A nil Columns converts nothing, for a document whose content isn't known.
type Columns struct {
	content []byte
	lines   Lines
	ascii   bool
}

// NewColumns reads the lines of content, the document's text.
func NewColumns(content []byte) *Columns {
	return &Columns{content: content, lines: NewLines(content), ascii: isASCII(content)}
}

// ToBytes is pos, a client's position, with its column counted in bytes. A
// column past the end of its line stays as far past the end.
func (columns *Columns) ToBytes(pos protocol.Position) protocol.Position {
	line, ok := columns.line(pos.Line)
	if !ok {
		return pos
	}

	units, i := uint32(0), 0
	for i < len(line) && units < pos.Character {
		r, size := utf8.DecodeRune(line[i:])
		width := uint32(utf16.RuneLen(r))
		if units+width > pos.Character {
			break
		}
		units += width
		i += size
	}
	if i == len(line) {
		i += int(pos.Character - units)
	}
	return protocol.Position{Line: pos.Line, Character: uint32(i)}
}

// ToUTF16 is pos, a server's position, with its column counted in UTF-16 code
// units for the client. A column past the end of its line stays as far past
// the end.
func (columns *Columns) ToUTF16(pos protocol.Position) protocol.Position {
	line, ok := columns.line(pos.Line)
	if !ok {
		return pos
	}

	end := min(int(pos.Character), len(line))
	units, i := uint32(0), 0
	for i < end {
		r, size := utf8.DecodeRune(line[i:])
		if i+size > end {
			break
		}
		units += uint32(utf16.RuneLen(r))
		i += size
	}
	if end == len(line) {
		units += pos.Character - uint32(end)
	}
	return protocol.Position{Line: pos.Line, Character: units}
}

// RangeToBytes is ToBytes for both ends of r.
func (columns *Columns) RangeToBytes(r protocol.Range) protocol.Range {
	return protocol.Range{Start: columns.ToBytes(r.Start), End: columns.ToBytes(r.End)}
}

// RangeToUTF16 is ToUTF16 for both ends of r.
func (columns *Columns) RangeToUTF16(r protocol.Range) protocol.Range {
	return protocol.Range{Start: columns.ToUTF16(r.Start), End: columns.ToUTF16(r.End)}
}

// line is the text of line n, up to the `\n` that ends it. It reports false
// when there is nothing to convert: the document is all ASCII, or has no line
// n.
func (columns *Columns) line(n uint32) ([]byte, bool) {
	if columns == nil || columns.ascii || int(n) >= len(columns.lines.starts) {
		return nil, false
	}
	start := columns.lines.starts[n]
	end := columns.lines.length
	if int(n)+1 < len(columns.lines.starts) {
		end = columns.lines.starts[n+1] - 1
	}
	return columns.content[start:end], true
}

func isASCII(content []byte) bool {
	for _, b := range content {
		if b >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
