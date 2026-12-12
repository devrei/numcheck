package numcheck

// Step 1, continued: find identifiers, the numbers that name something rather than count it.
//
// "Order A-1043", "SKU20417" and "ticket #1043" hold digits, but nobody means 1043 of anything.
// Such codes are read whole, as identifiers, and step 4 compares them only with identifiers: the
// same code, with case and separators ignored (match.go).
//
// A code is an identifier when it has at least MinIDDigits digits and either
//   - starts with a letter and runs on in letters, digits and the separators - _ / ("A-1043",
//     "SKU20417", "RTX4090"); or
//   - follows a number sign: "#1043", "№ 1043", "No. 1043", "Nr. 1043".
//
// Codes with fewer digits ("A4", "MP3", "COVID-19") and versions ("v1.2.3") stay as they were. A
// code that is a number with a currency or unit ("EUR1200") stays a quantity.

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Role says what a number is for, which decides how it may be compared.
type Role string

const (
	// Quantity counts or measures something ("3 items", "£42.50"). It is compared as a number:
	// rounding, conversions, near, derived. The zero value, left out of JSON.
	Quantity Role = ""
	// Identifier names something ("A-1043", "#1043", a value under an "order_id" key). It is
	// compared only with identifiers, as the same code; Value is 0 unless a JSON number gave it.
	Identifier Role = "identifier"
	// Either is a bare whole number inside a JSON string ("Room 101"): it may name or count, so it is
	// compared both ways. Only source values have it (source.go).
	Either Role = "either"
)

// MinIDDigits: a code needs at least this many digits to be read as an identifier.
const MinIDDigits = 3

// idCode is the code itself: letters and digits, joined by - _ or /.
const idCode = `[A-Za-z0-9]+(?:[-_/][A-Za-z0-9]+)*`

var (
	letterCodeRe = regexp.MustCompile(`[A-Za-z][A-Za-z0-9]*(?:[-_/][A-Za-z0-9]+)*`) // starts with a letter
	signedCodeRe = regexp.MustCompile(`(?:#|№ ?|\b(?:No|Nr|no|nr)\. ?)` + idCode)   // after a number sign
	idPrefixRe   = regexp.MustCompile(`^(?:#|№ ?|(?:No|Nr|no|nr)\. ?)`)
)

// identifiers finds the identifiers in text (digits already 0-9). Numbers read inside one are
// dropped from ns; one with a currency, unit or scale word keeps its place instead ("EUR1200").
func identifiers(text string, ns []Number) []Number {
	var ids []Number
	taken := func(start, end int) bool {
		for _, id := range ids {
			if start < id.End && end > id.Start {
				return true
			}
		}
		return false
	}
	for _, re := range []*regexp.Regexp{signedCodeRe, letterCodeRe} {
		for _, m := range re.FindAllStringIndex(text, -1) {
			start, end := m[0], m[1]
			if digitCount(text[start:end]) < MinIDDigits || !codeBoundary(text, start, end) ||
				taken(start, end) || measuredInside(ns, start, end) {
				continue
			}
			ids = append(ids, Number{Text: text[start:end], Start: start, End: end, Kind: Plain, Role: Identifier})
		}
	}
	if len(ids) == 0 {
		return ns
	}
	out := withoutOverlaps(ns, ids)
	sortByStart(out)
	return out
}

// codeBoundary reports whether text[start:end] is a whole code: not part of a longer word or code,
// and not a version ("v1.2.3", where a dot and a digit follow).
func codeBoundary(text string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(text[:start])
		if wordLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("-_/.", r) {
			return false
		}
	}
	if end < len(text) {
		r, _ := utf8.DecodeRuneInString(text[end:])
		if wordLetter(r) || unicode.IsDigit(r) {
			return false
		}
		if (r == '.' || r == ',') && end+1 < len(text) {
			if r2, _ := utf8.DecodeRuneInString(text[end+1:]); unicode.IsDigit(r2) {
				return false
			}
		}
	}
	return true
}

// measuredInside reports whether a number with a currency, unit or scale lies within [start, end).
func measuredInside(ns []Number, start, end int) bool {
	for _, n := range ns {
		if n.Start < end && n.End > start && (n.Kind != Plain || n.Unit != "" || n.Scale != 0) {
			return true
		}
	}
	return false
}

func digitCount(s string) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			count++
		}
	}
	return count
}

// idKey is what identifiers are compared by: the code without a number sign, in capitals, with
// ASCII letters and digits only, so "#a-1043", "A1043" and "a_1043" are all "A1043". Digits of any script
// count (normalize.go).
func idKey(code string) string {
	s := idPrefixRe.ReplaceAllString(strings.TrimSpace(normalize(code).text), "")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r - 'a' + 'A')
		case r >= 'A' && r <= 'Z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		}
	}
	return b.String()
}
