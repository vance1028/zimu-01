// Package text measures and reshapes the words on a cue.
//
// A subtitle is measured in cells, not in bytes and not in characters: a Han
// character, a kana, a full width punctuation mark and a Hangul syllable each take
// two cells on screen, and a Latin letter, a digit and an ASCII punctuation mark
// each take one. Every width the tool prints and every width a rule compares
// against is counted in cells.
package text

import (
	"strings"
	"unicode"
)

// Markup is the two tags a cue is allowed to carry, and neither of them takes up
// room on screen.
var markup = []string{"<i>", "</i>", "<b>", "</b>"}

// Bare drops the markup from a line.
func Bare(line string) string {
	out := line
	for _, tag := range markup {
		out = strings.ReplaceAll(out, tag, "")
	}
	return out
}

// Wide reports whether a rune takes two cells on screen.
func Wide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F: // Hangul jamo
		return true
	case r >= 0x2E80 && r <= 0x303E: // CJK radicals and punctuation
		return true
	case r >= 0x3041 && r <= 0x33FF: // kana, Hangul compatibility, CJK marks
		return true
	case r >= 0x3400 && r <= 0x4DBF: // CJK extension A
		return true
	case r >= 0x4E00 && r <= 0x9FFF: // CJK unified ideographs
		return true
	case r >= 0xA000 && r <= 0xA4CF: // Yi
		return true
	case r >= 0xAC00 && r <= 0xD7A3: // Hangul syllables
		return true
	case r >= 0xF900 && r <= 0xFAFF: // CJK compatibility ideographs
		return true
	case r >= 0xFE30 && r <= 0xFE4F: // CJK compatibility forms
		return true
	case r >= 0xFF01 && r <= 0xFF60: // full width forms
		return true
	case r >= 0xFFE0 && r <= 0xFFE6: // full width signs
		return true
	case r >= 0x20000 && r <= 0x3FFFD: // CJK extensions B and beyond
		return true
	}
	return false
}

// Cells is how much room a line takes on screen, markup dropped.
func Cells(line string) int {
	n := 0
	for _, r := range Bare(line) {
		if Wide(r) {
			n += 2
			continue
		}
		n++
	}
	return n
}

// Runes counts the characters on a line, markup dropped.
//
// This is not the width: it is what a per character limit compares against, and
// it differs from the width on every line that holds a Han character.
func Runes(line string) int {
	n := 0
	for range Bare(line) {
		n++
	}
	return n
}

// Bytes counts the bytes a line occupies, markup included.
func Bytes(line string) int {
	return len(line)
}

// WidestOf is the widest line of a cue, in cells.
func WidestOf(lines []string) int {
	widest := 0
	for _, line := range lines {
		if w := Cells(line); w > widest {
			widest = w
		}
	}
	return widest
}

// CellsOf is the total room a whole cue takes, in cells.
func CellsOf(lines []string) int {
	n := 0
	for _, line := range lines {
		n += Cells(line)
	}
	return n
}

// Blank reports whether a line has nothing on it once markup and spaces are gone.
func Blank(line string) bool {
	return strings.TrimSpace(Bare(line)) == ""
}

// Wrap breaks one line so that no piece is wider than the limit.
//
// Latin words are kept whole where they fit; a run of Han characters has no spaces
// to break at, so it is broken between characters. A limit below two cells cannot
// hold a wide character, so the line comes back whole.
func Wrap(line string, limit int) []string {
	bare := Bare(line)
	if limit < 2 || Cells(bare) <= limit {
		return []string{bare}
	}
	out := make([]string, 0, 2)
	var piece strings.Builder
	width := 0
	flush := func() {
		if piece.Len() > 0 {
			out = append(out, strings.TrimRight(piece.String(), " "))
			piece.Reset()
			width = 0
		}
	}
	for _, word := range chunks(bare) {
		w := Cells(word)
		if width > 0 && width+w > limit {
			flush()
		}
		if word == " " && width == 0 {
			continue
		}
		piece.WriteString(word)
		width += w
	}
	flush()
	return out
}

// chunks breaks a line into the smallest pieces Wrap is allowed to keep together:
// one wide character, one run of Latin word characters, or one space.
func chunks(bare string) []string {
	out := make([]string, 0, len(bare))
	var word strings.Builder
	for _, r := range bare {
		if Wide(r) || unicode.IsSpace(r) {
			if word.Len() > 0 {
				out = append(out, word.String())
				word.Reset()
			}
			if unicode.IsSpace(r) {
				out = append(out, " ")
				continue
			}
			out = append(out, string(r))
			continue
		}
		word.WriteRune(r)
	}
	if word.Len() > 0 {
		out = append(out, word.String())
	}
	return out
}

// Pad writes a value into a field of a given width in cells, padding on the right.
func Pad(value string, width int) string {
	w := Cells(value)
	if w >= width {
		return value
	}
	return value + strings.Repeat(" ", width-w)
}

// PadLeft writes a value into a field of a given width in cells, padding on the
// left.
func PadLeft(value string, width int) string {
	w := Cells(value)
	if w >= width {
		return value
	}
	return strings.Repeat(" ", width-w) + value
}

// Head is the first piece of a line, cut to a width in cells, with an ellipsis
// where something was cut.
func Head(line string, width int) string {
	bare := Bare(line)
	if Cells(bare) <= width || width < 2 {
		return bare
	}
	room := width - 1
	var b strings.Builder
	used := 0
	for _, r := range bare {
		w := 1
		if Wide(r) {
			w = 2
		}
		if used+w > room {
			break
		}
		b.WriteRune(r)
		used += w
	}
	return b.String() + "…"
}
