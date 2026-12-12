package numcheck

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Part of step 1: fractions and multiples, in words or digits.
//
// Fractions are read as percentages, and as approximate ones: "a third" is 33%, "half of" is 50%,
// "3分の1" (Japanese), "3分之1" (Chinese) and "3분의 1" (Korean) are one third. Chinese 百分之四十一
// arrives here as 100分之41 (numerals.go) and is 41%. 割 and 成 count tenths: 3割 is 30%.
//
// Multiples have their own Kind, Multiple: "twice as much", "3 times more", "2倍", "2배", "3x". Step 4
// compares them with ratios in the source, and step 6 with one source value divided by another
// (derive.go). "3 times a week" is a count, not a multiple, so where a language uses one word for
// both, a comparison word must follow ("as", "more", "plus", "más", "больше" ...).

// fractionWords are fractions written in words, and the percentage each stands for. A phrase must
// start a word ("half" is not the end of "behalf").
var fractionWords = map[string]float64{
	// English: "third" and "quarter" need "a" or "one" ("the third time", "the first quarter")
	"half of": 50, "half the": 50, "a half": 50, "one half": 50, "a third": 100.0 / 3, "one third": 100.0 / 3,
	"two thirds": 200.0 / 3, "a quarter": 25, "one quarter": 25, "three quarters": 75, "a fifth": 20, "a tenth": 10,
	"die Hälfte": 50, "ein Drittel": 100.0 / 3, "zwei Drittel": 200.0 / 3, "ein Viertel": 25, "drei Viertel": 75, // German
	"la moitié": 50, "un tiers": 100.0 / 3, "deux tiers": 200.0 / 3, "trois quarts": 75, // French
	"la mitad": 50, "un tercio": 100.0 / 3, "dos tercios": 200.0 / 3, "una cuarta parte": 25, "tres cuartas partes": 75, // Spanish
	"metade": 50, "um terço": 100.0 / 3, "dois terços": 200.0 / 3, // Portuguese
	"la metà": 50, "un terzo": 100.0 / 3, "due terzi": 200.0 / 3, "tre quarti": 75, // Italian
	"de helft": 50, "een derde": 100.0 / 3, "twee derde": 200.0 / 3, "een kwart": 25, // Dutch
	"половина": 50, "половину": 50, "треть": 100.0 / 3, "две трети": 200.0 / 3, "четверть": 25, "три четверти": 75, // Russian
	"połowa": 50, "jedna trzecia": 100.0 / 3, // Polish
	"yarısı": 50, "üçte biri": 100.0 / 3, // Turkish
	"setengah": 50, "sepertiga": 100.0 / 3, "seperempat": 25, // Indonesian, Malay
	"kalahati": 50,                           // Filipino
	"một nửa":  50, "một phần ba": 100.0 / 3, // Vietnamese
	"نصف": 50, "ثلث": 100.0 / 3, "ربع": 25, // Arabic
	"आधा": 50, "आधे": 50, "एक तिहाई": 100.0 / 3, // Hindi
	"절반": 50, "半分": 50, "半数": 50, "一半": 50, // Korean, Japanese, Chinese
}

// multipleWords are multiples written in words, and how many times each means.
var multipleWords = map[string]float64{
	"twice": 2, "double": 2, "triple": 3, // English: a comparison word must follow (comparisons)
	"doppelt so": 2, "dreimal so": 3, "le double": 2, "el doble": 2, "o dobro": 2, "il doppio": 2,
	"вдвое": 2, "втрое": 3, "dua kali lipat": 2, "두 배": 2, "세 배": 3,
}

// needsComparison are the multiple words that also count events ("twice a week").
var needsComparison = map[string]bool{"twice": true, "double": true, "triple": true}

// timesWords follow a number to make it a multiple, when a comparison word follows them:
// "3 times more", "3 fois plus", "3 veces más", "в 3 раза больше".
var timesWords = []string{"times", "fois", "veces", "vezes", "volte", "keer", "kez", "kali", "lần", "раза", "раз", "mal"}

// comparisons are the words that make "twice" or "3 times" a multiple rather than a count.
var comparisons = []string{
	"as", "more", "less", "higher", "lower", "larger", "bigger", "smaller", "greater", "longer", "the", "that",
	"what", "than", "mehr", "weniger", "so", "höher", "plus", "moins", "más", "menos", "mais", "più", "meno",
	"meer", "minder", "больше", "меньше", "дороже", "дешевле", "daha", "lebih", "hơn",
}

var (
	fractionRe   = regexp.MustCompile(wordsBefore(keys(fractionWords)))
	multipleRe   = regexp.MustCompile(wordsBefore(keys(multipleWords)))
	comparisonRe = regexp.MustCompile(`^[ \x{00A0}]*` + alternation(comparisons))
	// partsOfRe: "3分の1" (Japanese), "3分之1" (Chinese), "3분의 1" (Korean): one part of three.
	partsOfRe = regexp.MustCompile(`(\d+)[ \x{00A0}]*(?:分の|分之|분의)[ \x{00A0}]*(\d+)`)
)

// lookup finds a phrase in a table, case ignored: "Die Hälfte" is "die Hälfte".
func lookup(table map[string]float64, phrase string) float64 {
	for k, v := range table {
		if strings.EqualFold(k, phrase) {
			return v
		}
	}
	return 0
}

func keys(m map[string]float64) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// wordNumbers finds the fractions and multiples written in words in text, and fractions written
// as parts ("3分の1"). Each is a Number whose Words field says it was written in words.
func wordNumbers(text string) []Number {
	var out []Number
	add := func(start, end int, kind Kind, value float64) {
		out = append(out, Number{Text: text[start:end], Start: start, End: end, Kind: kind, Value: value, Approx: true, Words: true})
	}
	for _, m := range fractionRe.FindAllStringIndex(text, -1) {
		start, end := phraseBounds(text, m, fractionWords)
		if !phraseEnds(text, start, end) {
			continue
		}
		add(start, end, Percent, math.Round(lookup(fractionWords, text[start:end])))
	}
	for _, m := range multipleRe.FindAllStringIndex(text, -1) {
		start, end := phraseBounds(text, m, multipleWords)
		if !phraseEnds(text, start, end) {
			continue
		}
		word := strings.ToLower(text[start:end])
		if needsComparison[word] && !comparisonRe.MatchString(text[end:]) {
			continue // "twice a week": a count
		}
		add(start, end, Multiple, lookup(multipleWords, word))
	}
	for _, m := range partsOfRe.FindAllStringSubmatchIndex(text, -1) {
		whole, _ := strconv.ParseFloat(text[m[2]:m[3]], 64)
		part, _ := strconv.ParseFloat(text[m[4]:m[5]], 64)
		if whole > 0 && part <= whole {
			// 100分之41 is exactly 41%; other parts are approximate, rounded like "a third" (33%).
			out = append(out, Number{Text: text[m[0]:m[1]], Start: m[0], End: m[1], Kind: Percent,
				Value: math.Round(part / whole * 100), Approx: whole != 100, Words: true})
		}
	}
	return out
}

// phraseBounds trims a match of fractionRe or multipleRe to the phrase itself: the patterns also
// take the character before and after it, to check the phrase stands on its own.
func phraseBounds(text string, m []int, phrases map[string]float64) (start, end int) {
	lower := strings.ToLower(text[m[0]:m[1]])
	for _, p := range keys(phrases) {
		if i := strings.Index(lower, strings.ToLower(p)); i >= 0 && len(p) > end-start {
			start, end = m[0]+i, m[0]+i+len(p)
		}
	}
	return start, end
}

// phraseEnds reports whether a phrase found at text[start:end] ends there: in a spaced script the
// next character must not be a letter ("halfway" is not "half"); in Korean, Japanese and Chinese a
// particle may follow at once ("절반이", "半分が").
func phraseEnds(text string, start, end int) bool {
	last, _ := utf8.DecodeLastRuneInString(text[start:end])
	if unicode.In(last, unspacedScripts...) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(text[end:])
	return end == len(text) || !unicode.IsLetter(next)
}

// withoutOverlaps drops the numbers inside a fraction or multiple found in words or parts: the 3
// and the 1 of "3分の1" are part of one third, not numbers of their own.
func withoutOverlaps(ns, words []Number) []Number {
	var out []Number
	for _, n := range ns {
		inside := false
		for _, w := range words {
			if n.Start >= w.Start && n.End <= w.End || n.Start < w.End && n.End > w.Start {
				inside = true
				break
			}
		}
		if !inside {
			out = append(out, n)
		}
	}
	return append(out, words...)
}

// timesUnit reads a multiple or tenths unit after a number: 倍 배 x × -fach make a multiple;
// a times word makes one only when a comparison word follows ("3 times more", not "3 times a week");
// 割 and 成 count tenths, so 3割 is 30%. ok is false when unit is none of these.
func timesUnit(n *Number, unit, after string) (ok bool) {
	switch {
	case unit == "倍" || unit == "배" || unit == "x" || unit == "×" || strings.HasSuffix(unit, "fach"):
		n.Kind = Multiple
	case unit == "割" || unit == "成":
		n.Kind, n.Value = Percent, n.Value*10
		if n.Other != nil {
			n.Other.Value *= 10
		}
	case contains(timesWords, unit):
		if comparisonRe.MatchString(after) {
			n.Kind = Multiple
		}
	default:
		return false
	}
	return true
}
