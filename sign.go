package numcheck

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Part of step 1: signs. A number may be written negative, "-5%", "−£12" or "minus 3 kWh", or
// with a plus, "+5%". Its Value then carries the sign, and Signed records that the answer wrote
// one (step 4 uses this: convert.go, signedCandidates).
//
// The same marks join numbers, so a sign counts only where nothing it could join comes before it:
//   - "4-7 p.m." and "4 – 7" are ranges, and "10 − 3" or "10 minus 3" are sums: a digit (or a
//     percent sign) comes before the mark, so the 7 and the 3 are not negative;
//   - "COVID-19" and "A-5" are names: a letter touches the mark (except in Korean, Chinese and
//     Japanese, where words touch numbers: 変化は－５％);
//   - "costs – 5 pounds" is a dash in a sentence: a sign must touch its number.

// signMarks are the characters written as a sign before a number, and whether each is negative.
// The en dash stands in for a minus in much typeset text, and the no-break hyphen where a writer
// keeps the sign on its number's line; full-width forms come from Chinese and Japanese.
var signMarks = map[rune]bool{
	'-': true, '−': true, '–': true, '‑': true, '－': true, // hyphen-minus, U+2212 minus, U+2013 en dash, U+2011 no-break hyphen, full-width
	'+': false, '＋': false,
}

// minusWords before a number make it negative: "minus 5", "минус 5", "마이너스 5", "マイナス5",
// Chinese 负5 and 零下5 ("below zero"). French moins, Spanish menos and Italian meno are left out:
// before a number they mostly mean "at least" (au moins 5, al menos 5) or "more or less" (più o meno).
var minusWords = []string{
	"minus", "negative", "минус", "мінус", "eksi", "âm", "negatif",
	"마이너스", "マイナス", "负", "負", "零下",
}

var (
	// minusBeforeRe matches a minus word that stands on its own just before a number.
	minusBeforeRe = regexp.MustCompile(wordsBefore(minusWords) + `[ \x{00A0}]*$`)
	// minusWordRe finds just the word, without the character before it.
	minusWordRe = regexp.MustCompile(alternation(minusWords) + `[ \x{00A0}]*$`)
	// currencyBeforeSignRe matches a currency written before the sign, "£-12", standing on its own.
	currencyBeforeSignRe = regexp.MustCompile(`(?:^|[^\pL])(` + currencyBeforePattern + `)` + sp + `$`)
)

// withSigns gives each number the sign written before it, if any, widening the number to take it
// in. Dates and clock times have no sign.
func withSigns(text string, ns []Number) []Number {
	for i := range ns {
		n := &ns[i]
		if n.Kind == Date || n.Kind == Time {
			continue
		}
		start, negative, ok := signBefore(text, n.Start)
		if !ok {
			continue
		}
		n.Signed = true
		if negative {
			n.Value = -n.Value
			if n.Other != nil {
				n.Other.Value = -n.Other.Value
			}
		}
		n.Start, n.Text = start, text[start:n.End]
		if n.Kind == Plain && n.Unit == "" { // "£-12": the currency comes before the sign
			lead, offset := tail(text, start)
			if m := currencyBeforeSignRe.FindStringSubmatchIndex(lead); m != nil {
				n.Kind, n.Unit = Money, currencyBefore[lead[m[2]:m[3]]]
				n.Start, n.Text = offset+m[2], text[offset+m[2]:n.End]
			}
		}
	}
	return ns
}

// signBefore finds a sign written just before text[at:]: a mark touching the number, or a minus
// word. It returns where the sign starts and whether it is negative; ok is false for none.
func signBefore(text string, at int) (start int, negative, ok bool) {
	before := text[:at]
	if r, size := utf8.DecodeLastRuneInString(before); size > 0 {
		if neg, isMark := signMarks[r]; isMark {
			start = at - size
			prev, _ := utf8.DecodeLastRuneInString(text[:start])
			name := unicode.IsLetter(prev) && !unicode.In(prev, unspacedScripts...) // Japanese 変化は－５％ is a sign
			if start > 0 && (name || unicode.IsDigit(prev)) {
				return 0, false, false // "COVID-19", "4-7"
			}
			if joinsNumbers(text[:start]) {
				return 0, false, false // "4 – 7", "10 - 3"
			}
			return start, neg, true
		}
	}
	if lead, offset := tail(text, at); minusBeforeRe.MatchString(lead) {
		loc := minusWordRe.FindStringIndex(lead)
		if loc != nil && !joinsNumbers(text[:offset+loc[0]]) {
			return offset + loc[0], true, true
		}
	}
	return 0, false, false
}

// inBrackets marks money written alone in round brackets, "(£12)", as accounts write a loss. Prose
// brackets amounts too, "the fee (£12) is due", so the number stays positive: Brackets only lets
// it match a negative value without the doubt that its sign was left off (convert.go).
func inBrackets(text string, ns []Number) {
	for i := range ns {
		n := &ns[i]
		if n.Kind != Money || n.Signed {
			continue
		}
		open, _ := utf8.DecodeLastRuneInString(text[:n.Start])
		shut, _ := utf8.DecodeRuneInString(text[n.End:])
		n.Brackets = (open == '(' && shut == ')') || (open == '（' && shut == '）')
	}
}

// joinsNumbers reports whether the text before a sign ends in a number, so the sign is a range
// dash or a minus between two numbers rather than a sign: "4 – 7", "10 − 3", "41% - 5".
func joinsNumbers(before string) bool {
	before = strings.TrimRight(before, "   ")
	r, _ := utf8.DecodeLastRuneInString(before)
	return unicode.IsDigit(r) || r == '%'
}
