package numcheck

// Step 1, continued: read dates written with a month name, or with the year, month and day marks
// of Chinese, Japanese and Korean, into their ISO 8601 form (positions.go).
//
//   - A day and a month name, in either order, with an optional year: "7 January 2015", "January 7,
//     2015", "7th of January", "7. Januar 2015", "7 de enero de 2015", "7 января 2015 г.",
//     "7 בינואר 2015" (Hebrew writes "in" before the month), Tagalog "Enero 7, 2015" and
//     "ika-7 ng Enero", and with the year first: Hungarian "2015. január 7.", Kazakh "2015 ж. 7
//     қаңтар". Month names come from Unicode CLDR for every language numcheck reads
//     (months_cldr.go). An abbreviation counts only with a year ("Dec 5, 2025"), since many are
//     words too: "set 5 timers", "out 3 times".
//   - A Thai date gives its year in the Buddhist era, 543 years ahead: 7 มกราคม 2558 is 2015-01-07.
//   - 2015年1月7日, 1月7日 (Chinese and Japanese) and 2015년 1월 7일, 1월 7일 (Korean).
//
// A date without a year gets ISO 8601's form for one, "--01-07" (as vCard, RFC 6350, writes it),
// and matches that day in any year.

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// wordDateRes read a date in each order: year, month, day; year, day, month; day, month, year;
	// month, day, year. Groups 1, 2 and 3 are always the year, month and day. The month is any word,
	// looked up in the CLDR tables afterwards: a pattern listing all 750 names would be slow. A word
	// may hold abbreviation marks (Thai ก.ค., Hebrew ינו׳, Hindi जन॰); Vietnamese writes months as
	// "tháng 1".
	wordDateRes = func() []*regexp.Regexp {
		month := `ב?(?P<month>(?i:tháng|thg)[ \x{00A0}]\d{1,2}|[\pL\pM][\pL\pM.׳॰]*)`        // ב: Hebrew "in"
		day := `(?:ika-?)?(?P<day>\d{1,2})(?:st|nd|rd|th|er|º|°)?`                           // ika-: Tagalog ordinal
		year := `(?:(?:พ\.ศ\.|ค\.ศ\.)[ \x{00A0}]*)?(?P<year>\d{4})(?: ?ж\.)?`                // Thai era; Kazakh "year"
		gap := `[ \x{00A0}]*[,.\-/]?[ \x{00A0}]*(?:(?:de|del|of|ng|năm|жылғы)[ \x{00A0}]+)?` // "7 de enero"
		var out []*regexp.Regexp
		for _, order := range []string{
			year + gap + month + gap + day + `\.?`, // Hungarian "2015. január 7."
			year + gap + day + gap + month,         // Kazakh "2015 ж. 7 қаңтар"
			day + gap + month + `(?:` + gap + year + `)?`,
			month + gap + day + `(?:` + gap + year + `)?`,
		} {
			out = append(out, regexp.MustCompile(order))
		}
		return out
	}()
	// cjkDateRe: year, month, day with 年月日 (Chinese and Japanese; 号 and 號 for the day in Chinese)
	// or 년월일 (Korean).
	cjkDateRe = regexp.MustCompile(`(?:(\d{4}) ?年 ?)?(\d{1,2}) ?月 ?(\d{1,2}) ?[日号號]` +
		`|(?:(\d{4}) ?년 ?)?(\d{1,2}) ?월 ?(\d{1,2}) ?일`)
)

// wordDates reads the dates in text written with month names or date marks, skipping any that
// start inside taken. It returns them with the spans they cover.
func wordDates(text string, taken [][2]int) (ns []Number, spans [][2]int) {
	for pos := 0; pos < len(text); {
		// The date that starts first, in whichever order; the longest when two start together.
		var best Number
		found := false
		for _, re := range wordDateRes {
			if n, ok := nextWordDate(text, pos, re, taken); ok &&
				(!found || n.Start < best.Start || n.Start == best.Start && n.End > best.End) {
				best, found = n, true
			}
		}
		if !found {
			break
		}
		ns = append(ns, best)
		spans = append(spans, [2]int{best.Start, best.End})
		pos = best.End
	}
	for _, m := range cjkDateRe.FindAllStringSubmatchIndex(text, -1) {
		if inside(taken, m[0]) || !boundary(text, m[0], m[1]) {
			continue
		}
		g := 1
		if m[2*5] >= 0 {
			g = 4 // Korean
		}
		if n, ok := dateAt(text, m[0], m[1], atoi(text, m, g), atoi(text, m, g+1), atoi(text, m, g+2)); ok {
			ns = append(ns, n)
			spans = append(spans, [2]int{m[0], m[1]})
		}
	}
	return ns, spans
}

// nextWordDate finds the first date re reads in text from pos on, outside taken. A match that is no
// date ("Room 7", whose month word is no month) doesn't end the search: the next one may start
// inside it ("Room 7 January 2015").
func nextWordDate(text string, pos int, re *regexp.Regexp, taken [][2]int) (Number, bool) {
	for pos < len(text) {
		found := re.FindStringSubmatchIndex(text[pos:])
		if found == nil {
			return Number{}, false
		}
		m := make([]int, len(found))
		for i, at := range found {
			m[i] = at
			if at >= 0 {
				m[i] += pos
			}
		}
		if n, ok := wordDate(text, m, re); ok && !inside(taken, m[0]) {
			return n, true
		}
		_, size := utf8.DecodeRuneInString(text[m[0]:])
		pos = m[0] + size
	}
	return Number{}, false
}

// wordDate reads a match m of re as a date: false when it stands inside a word or code, its
// month word is no month name (or an abbreviation without a year), or there is no such day.
func wordDate(text string, m []int, re *regexp.Regexp) (Number, bool) {
	if !boundary(text, m[0], m[1]) {
		return Number{}, false
	}
	y, d := atoi(text, m, re.SubexpIndex("year")), atoi(text, m, re.SubexpIndex("day"))
	name := strings.TrimRight(strings.ToLower(sub(text, m, re.SubexpIndex("month"))), ".")
	mo, full := monthNames[name]
	if !full && y > 0 {
		mo = monthAbbreviations[name] // an abbreviation only with a year
	}
	if r, _ := utf8.DecodeRuneInString(name); unicode.Is(unicode.Thai, r) && y >= 2400 {
		y -= 543 // the Buddhist era
	}
	return dateAt(text, m[0], m[1], y, mo, d)
}

// dateAt is the date text[start:end], or false when there is no such day: month 0 (no month name
// read), day 31 in a 30-day month, 29 February outside a leap year. Year 0 means none was written.
func dateAt(text string, start, end, y, mo, d int) (Number, bool) {
	if mo < 1 || mo > 12 || d < 1 || d > daysIn(y, mo) {
		return Number{}, false
	}
	iso := fmt.Sprintf("--%02d-%02d", mo, d)
	if y > 0 {
		iso = fmt.Sprintf("%04d-%02d-%02d", y, mo, d)
	}
	return Number{Text: text[start:end], Start: start, End: end, Kind: Date, Role: Position, ISO: iso}, true
}

// daysIn is the number of days in a month; February has 29 when no year is given.
func daysIn(y, mo int) int {
	switch mo {
	case 2:
		if y == 0 || y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}
