package numcheck

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Part of step 1: words around a number that change how it is read, in many languages.
//
//   - Hedges ("about 40%") widen the margin for Near (match.go). Most languages put them before
//     the number; Korean, Japanese and Chinese also put them after ("40% 정도", "40%ほど").
//   - Percent words ("41 Prozent", "41 процент") make a number a percentage, as "%" does.
//     Turkish puts its word first: "yüzde 41".
//   - Clock words ("16 Uhr", "16時", "16시") make a number an hour of the day, as ":00" does;
//     "오후", "午後", "下午" before a number mean afternoon, as "p.m." does after it.

// hedgesBefore are words just before a number that mean it is approximate.
var hedgesBefore = []string{
	"about", "around", "roughly", "approximately", "nearly", "almost", "some", "~", "≈", // English
	"etwa", "ungefähr", "rund", "ca.", "circa", "knapp", "fast", // German
	"environ", "presque", "près de", "quelque", // French
	"aproximadamente", "alrededor de", "cerca de", "casi", "unos", "unas", // Spanish, Portuguese
	"quase", "uns", "umas", // Portuguese
	"quasi", "intorno a", // Italian
	"ongeveer", "bijna", "zo'n", // Dutch
	"ungefär", "nästan", "cirka", // Swedish
	"około", "prawie", "ok.", // Polish
	"около", "примерно", "почти", "приблизительно", // Russian
	"близько", "приблизно", "майже", // Ukrainian
	"περίπου", "σχεδόν", // Greek
	"yaklaşık", "neredeyse", // Turkish
	"sekitar", "kira-kira", "hampir", // Indonesian, Malay
	"mga", "halos", "humigit-kumulang", // Filipino
	"khoảng", "gần", "xấp xỉ", // Vietnamese
	"حوالي", "نحو", "تقريبا", "تقريبًا", // Arabic
	"حدود", "تقریباً", "تقریبا", // Persian
	"כמעט",                            // Hebrew
	"लगभग", "करीब", "क़रीब", "तकरीबन", // Hindi
	"প্রায়",          // Bengali
	"ประมาณ", "เกือบ", // Thai
	"약", "대략", "거의", // Korean
	"约", "大约", "大概", "将近", "近", // Chinese
	"約", "およそ", "大体", "ほぼ", // Japanese
}

// hedgesAfter are words just after a number that mean it is approximate.
var hedgesAfter = []string{
	"정도", "쯤", "가량", // Korean
	"ほど", "くらい", "ぐらい", "程度", // Japanese
	"左右", "上下", "前后", "前後", // Chinese
	"בערך", // Hebrew
}

// percentWords after a number make it a percentage.
var percentWords = []string{
	"percent", "per cent", "prozent", "pour cent", "pourcent", "por ciento", "por cento", "per cento",
	"procent", "procento", "procenta", "процент", "процента", "процентов", "відсоток",
	"відсотки", "відсотків", "τοις εκατό", "persen", "porsyento", "phần trăm", "في المئة", "بالمئة",
	"درصد", "אחוז", "אחוזים", "प्रतिशत", "শতাংশ", "เปอร์เซ็นต์", "퍼센트", "パーセント",
}

// percentWordsBefore come before the number: Turkish "yüzde 41".
var percentWordsBefore = []string{"yüzde"}

// clockWords after a number make it an hour of the day: "16 Uhr", "16時", "16시", "16 giờ".
// 시 and 時 followed by 간 / 間 mean hours of time, not a clock time: "3시간", "3時間".
var clockWords = []string{"uhr", "時", "시", "giờ"}

// afternoonBefore are words before a number meaning p.m.: "오후 4시", "午後4時", "下午4点".
var afternoonBefore = []string{"오후", "午後", "下午", "晚上"}

// alternation is a regular expression matching any of words, longest first, case ignored. A word
// ending in a Latin letter must end there: "uhr" is not the start of "uhrzeit".
func alternation(words []string) string {
	ws := append([]string(nil), words...)
	sort.Slice(ws, func(i, j int) bool { return len(ws[i]) > len(ws[j]) })
	for i, w := range ws {
		ws[i] = strings.ReplaceAll(regexp.QuoteMeta(w), " ", `[ \x{00A0}]`)
		if last := w[len(w)-1]; last < 128 && (last|0x20 >= 'a' && last|0x20 <= 'z') {
			ws[i] += `\b`
		}
	}
	return `(?i:` + strings.Join(ws, "|") + `)`
}

// wordsBefore is a regular expression for any of words ending just before a number. A word from a
// spaced script must start a word ("some" is not the end of "handsome"); one from an unspaced
// script may touch the letters before it ("大约" ends in "约").
func wordsBefore(words []string) string {
	var spaced, unspaced []string
	for _, w := range words {
		if r, _ := utf8.DecodeRuneInString(w); unicode.In(r, unspacedScripts...) {
			unspaced = append(unspaced, w)
		} else {
			spaced = append(spaced, w)
		}
	}
	var alts []string
	if len(spaced) > 0 {
		alts = append(alts, `(?:^|\P{L})`+alternation(spaced))
	}
	if len(unspaced) > 0 {
		alts = append(alts, alternation(unspaced))
	}
	return `(?:` + strings.Join(alts, "|") + `)`
}

// lookBack is how far before a number its words are looked for, in bytes: room for the longest
// hedge, percent, afternoon or minus word ("приблизительно", 28 bytes), the character before it,
// and spaces. Looking at no more keeps reading a long text linear: a regular expression anchored
// at the end with $ still scans everything before it.
const lookBack = 64

// tail is the last lookBack bytes of text[:at], cut between characters, and where it starts.
func tail(text string, at int) (string, int) {
	start := max(0, at-lookBack)
	for start > 0 && !utf8.RuneStart(text[start]) {
		start++
	}
	return text[start:at], start
}

var (
	hedgeBeforeRe     = regexp.MustCompile(wordsBefore(hedgesBefore) + `\s*$`)
	hedgeAfterRe      = regexp.MustCompile(`^\s*` + alternation(hedgesAfter))
	afternoonBeforeRe = regexp.MustCompile(wordsBefore(afternoonBefore) + `\s*$`)
	percentBeforeRe   = regexp.MustCompile(wordsBefore(percentWordsBefore) + `\s+$`)
	// percentWordBeforeRe finds just the word, without the character before it.
	percentWordBeforeRe = regexp.MustCompile(alternation(percentWordsBefore) + `\s+$`)
)

// hedged reports whether a hedge word sits just before or just after a number. A percent word
// before the number may come between: "yaklaşık yüzde 41".
func hedged(before, after string) bool {
	if loc := percentWordBeforeRe.FindStringIndex(before); loc != nil {
		before = before[:loc[0]] // drop "yüzde" and look for a hedge before it
	}
	return hedgeBeforeRe.MatchString(before) || hedgeAfterRe.MatchString(after)
}

// isPercentWord and isClockWord say what a word matched after a number means.
func isPercentWord(w string) bool { return contains(percentWords, w) }
func isClockWord(w string) bool   { return contains(clockWords, w) }

func contains(words []string, w string) bool {
	w = strings.ToLower(strings.ReplaceAll(w, " ", " "))
	for _, x := range words {
		if x == w {
			return true
		}
	}
	return false
}

// hoursNotClock reports whether a clock word is the start of a word for hours of time ("3시간").
func hoursNotClock(word, after string) bool {
	return (word == "시" && strings.HasPrefix(after, "간")) || (word == "時" && strings.HasPrefix(after, "間"))
}
