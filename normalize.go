package numcheck

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Part of step 1: before numbers are found, every script's digits are written 0-9.
//
// Arabic writes 41 as ٤١, Persian as ۴۱, Hindi as ४१, Bengali as ৪১, Thai as ๔๑, and Chinese and
// Japanese text often uses full-width ４１. Unicode gives every such digit the "decimal digit"
// category, in runs of ten from zero, so one rule reads them all (digitValue); there is no list
// of scripts to keep up to date.
//
// A few marks are rewritten too: the Arabic decimal and thousands separators (٫ ٬) and the Arabic
// and full-width percent signs (٪ ％).
//
// Rewriting changes byte offsets, so normalized remembers where each byte came from, and the
// numbers found are given offsets and text from the original.

// normalized is a text rewritten for finding numbers, with a map back to the original.
type normalized struct {
	text string
	from []int // from[i] is the original offset of byte i of text; from[len(text)] is the original's length
}

// marks rewritten to their ASCII form.
var asciiMarks = map[rune]byte{
	'٫': '.', // U+066B ARABIC DECIMAL SEPARATOR
	'٬': ',', // U+066C ARABIC THOUSANDS SEPARATOR
	'٪': '%', // U+066A ARABIC PERCENT SIGN
	'％': '%', // U+FF05 FULLWIDTH PERCENT SIGN
}

func normalize(text string) normalized {
	var b strings.Builder
	from := make([]int, 0, len(text)+1)
	for i, r := range text {
		switch {
		case r > utf8.RuneSelf && unicode.IsDigit(r):
			b.WriteByte(byte('0' + digitValue(r)))
			from = append(from, i)
		case asciiMarks[r] != 0:
			b.WriteByte(asciiMarks[r])
			from = append(from, i)
		default:
			b.WriteRune(r)
			for j := range utf8.RuneLen(r) {
				from = append(from, i+j)
			}
		}
	}
	from = append(from, len(text))
	return normalized{b.String(), from}
}

// digitValue is the value, 0-9, of a decimal digit in any script. Unicode places each script's
// digits in a run of ten from zero, and runs that touch (as the mathematical digits do) are whole
// runs of ten, so the digit's place counted from the start of its run, modulo ten, is its value.
func digitValue(r rune) int {
	start := r
	for unicode.IsDigit(start - 1) {
		start--
	}
	return int(r-start) % 10
}

// original turns a normalized byte offset into the original text's offset.
func (n normalized) original(i int) int { return n.from[i] }
