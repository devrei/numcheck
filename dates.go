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
//   - A range of days in one month gives two dates, as CLDR's interval formats write it: "May
//     28-29, 2024" is 2024-05-28 and 2024-05-29, and so is "28–29 May 2024".
//   - A Thai date gives its year in the Buddhist era, 543 years ahead: 7 มกราคม 2558 is 2015-01-07.
//   - 2015年1月7日, 1月7日 (Chinese and Japanese) and 2015년 1월 7일, 1월 7일 (Korean), with Japanese
//     era years (令和7年 is 2025, 平成27年 2015, 元年 the first year) and Taiwan's (民國104年 is 2015).
//   - Dates in numbers, with a four-digit year: year first is year, month, day (2015/01/07, Korean
//     "2015. 1. 7."); dots after the day are day first (07.01.2015, as German, Russian and others
//     write it); with / or -, a part over 12 says which comes first (25/03/2015, 03/25/2015).
//     Otherwise (07/01/2015) the date is 7 January in most of the world and 1 July in the US, so it
//     has both readings, as "1,234" has (decimal.go). settleDates reads them all one way when
//     Options.DateOrder says which, or when the answer's other dates agree; failing that, step 4
//     keeps the reading a source gives.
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
		// A range of days in one month, as CLDR's interval formats write it: "May 28–29, 2024".
		day2 := `[ \x{00A0}]*[-\x{2013}\x{2014}][ \x{00A0}]*(?P<day2>\d{1,2})(?:st|nd|rd|th|er|º|°)?`
		var out []*regexp.Regexp
		for _, order := range []string{
			year + gap + month + gap + day + `\.?`, // Hungarian "2015. január 7."
			year + gap + day + gap + month,         // Kazakh "2015 ж. 7 қаңтар"
			day + gap + month + `(?:` + gap + year + `)?`,
			month + gap + day + `(?:` + gap + year + `)?`,
			day + day2 + gap + month + `(?:` + gap + year + `)?`, // "28–29 May 2024"
			month + gap + day + day2 + `(?:` + gap + year + `)?`, // "May 28-29, 2024"
		} {
			out = append(out, regexp.MustCompile(order))
		}
		return out
	}()
	// cjkDateRe: year, month, day with 年月日 (Chinese and Japanese; 号 and 號 for the day in Chinese)
	// or 년월일 (Korean). The year may count from an era: 令和7年.
	cjkDateRe = regexp.MustCompile(`(?:(?:(?P<year>\d{4})|(?P<era>令和|平成|昭和|大正|明治|民國|民国) ?(?P<eraYear>\d{1,3}|元)) ?年 ?)?` +
		`(?P<month>\d{1,2}) ?月 ?(?P<day>\d{1,2}) ?[日号號]`)
	koDateRe = regexp.MustCompile(`(?:(?P<year>\d{4}) ?년 ?)?(?P<month>\d{1,2}) ?월 ?(?P<day>\d{1,2}) ?일`)

	// numericDateRe: a day and month in either order, then a four-digit year; the separators must
	// match (checked in numericDate). ymdDateRe: a year first.
	numericDateRe = regexp.MustCompile(`(?P<a>\d{1,2})(?P<sep1>[/.\-])(?P<b>\d{1,2})(?P<sep2>[/.\-])(?P<year>\d{4})`)
	ymdDateRe     = regexp.MustCompile(`(?P<year>\d{4})(?P<sep1>[/.\-]) ?(?P<month>\d{1,2})(?P<sep2>[/.\-]) ?(?P<day>\d{1,2})\.?`)
)

// wordDates reads the dates in text written with month names or date marks, skipping any that
// start inside taken. It returns them with the spans they cover.
func wordDates(text string, taken [][2]int) (ns []Number, spans [][2]int) {
	for pos := 0; pos < len(text); {
		// The date that starts first, in whichever order; the longest when two start together. A
		// range gives two dates.
		var best []Number
		for _, re := range wordDateRes {
			if d := nextWordDate(text, pos, re, taken); d != nil && (best == nil || d[0].Start < best[0].Start ||
				d[0].Start == best[0].Start && d[len(d)-1].End > best[len(best)-1].End) {
				best = d
			}
		}
		if best == nil {
			break
		}
		start, end := best[0].Start, best[len(best)-1].End
		ns = append(ns, best...)
		spans = append(spans, [2]int{start, end})
		pos = end
	}
	for _, re := range []*regexp.Regexp{cjkDateRe, koDateRe} {
		for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
			if inside(taken, m[0]) || !boundary(text, m[0], m[1]) {
				continue
			}
			y := atoi(text, m, re.SubexpIndex("year"))
			if era := re.SubexpIndex("era"); era > 0 && m[2*era] >= 0 {
				y = eraStart[sub(text, m, era)] + atoi(text, m, re.SubexpIndex("eraYear"))
				if sub(text, m, re.SubexpIndex("eraYear")) == "元" {
					y++ // 元年: the era's first year
				}
			}
			if n, ok := dateAt(text, m[0], m[1], y, atoi(text, m, re.SubexpIndex("month")), atoi(text, m, re.SubexpIndex("day"))); ok {
				ns = append(ns, n)
				spans = append(spans, [2]int{m[0], m[1]})
			}
		}
	}
	for _, re := range []*regexp.Regexp{ymdDateRe, numericDateRe} {
		for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
			if inside(taken, m[0]) || inside(spans, m[0]) || !boundary(text, m[0], m[1]) {
				continue
			}
			if n, ok := numericDate(text, m, re); ok {
				ns = append(ns, n)
				spans = append(spans, [2]int{m[0], m[1]})
			}
		}
	}
	return ns, spans
}

// nextWordDate finds the first date re reads in text from pos on, outside taken: one date, or two
// for a range. A match that is no date ("Room 7", whose month word is no month) doesn't end the
// search: the next one may start inside it ("Room 7 January 2015").
func nextWordDate(text string, pos int, re *regexp.Regexp, taken [][2]int) []Number {
	for pos < len(text) {
		found := re.FindStringSubmatchIndex(text[pos:])
		if found == nil {
			return nil
		}
		m := make([]int, len(found))
		for i, at := range found {
			m[i] = at
			if at >= 0 {
				m[i] += pos
			}
		}
		if d := wordDate(text, m, re); d != nil && !inside(taken, m[0]) {
			return d
		}
		_, size := utf8.DecodeRuneInString(text[m[0]:])
		pos = m[0] + size
	}
	return nil
}

// wordDate reads a match m of re as a date, or two for a range: nil when it stands inside a word
// or code, its month word is no month name (or an abbreviation without a year), or there is no
// such day. A range's first date is written up to its first day ("May 28" of "May 28-29, 2024"),
// its second from its second day ("29, 2024"); the second day must come after the first.
func wordDate(text string, m []int, re *regexp.Regexp) []Number {
	if !boundary(text, m[0], m[1]) {
		return nil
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
	g2 := re.SubexpIndex("day2")
	if g2 < 0 {
		if n, ok := dateAt(text, m[0], m[1], y, mo, d); ok {
			return []Number{n}
		}
		return nil
	}
	d2, dayEnd := atoi(text, m, g2), m[2*re.SubexpIndex("day")+1]
	first, ok1 := dateAt(text, m[0], dayEnd, y, mo, d)
	second, ok2 := dateAt(text, m[2*g2], m[1], y, mo, d2)
	if !ok1 || !ok2 || d2 <= d {
		return nil
	}
	return []Number{first, second}
}

// eraStart is the year before each era's first: 令和1年 is 2019. 民國 counts from the Republic of
// China's founding in 1912, the way Taiwan writes years.
var eraStart = map[string]int{
	"令和": 2018, "平成": 1988, "昭和": 1925, "大正": 1911, "明治": 1867,
	"民國": 1911, "民国": 1911,
}

// numericDate reads a match of ymdDateRe or numericDateRe: false when its separators differ or no
// reading gives a real day. A day-and-month date that could be read both ways keeps the month-first
// reading in Other.
func numericDate(text string, m []int, re *regexp.Regexp) (Number, bool) {
	if sub(text, m, re.SubexpIndex("sep1")) != sub(text, m, re.SubexpIndex("sep2")) {
		return Number{}, false
	}
	y := atoi(text, m, re.SubexpIndex("year"))
	if re == ymdDateRe {
		return dateAt(text, m[0], m[1], y, atoi(text, m, re.SubexpIndex("month")), atoi(text, m, re.SubexpIndex("day")))
	}
	a, b := atoi(text, m, re.SubexpIndex("a")), atoi(text, m, re.SubexpIndex("b"))
	dayFirst, dOK := dateAt(text, m[0], m[1], y, b, a)
	monthFirst, mOK := dateAt(text, m[0], m[1], y, a, b)
	switch {
	case sub(text, m, re.SubexpIndex("sep1")) == ".": // 07.01.2015: dots are written day first
		dayFirst.dateOrder = DayFirst
		return dayFirst, dOK
	case dOK && mOK && a != b:
		dayFirst.Other = &Reading{ISO: monthFirst.ISO}
		return dayFirst, true
	case dOK:
		if !mOK {
			dayFirst.dateOrder = DayFirst // 25/03/2015
		}
		return dayFirst, true
	case mOK:
		monthFirst.dateOrder = MonthFirst // 03/25/2015
		return monthFirst, true
	}
	return Number{}, false
}

// DateOrder says which comes first in a date like 07/01/2015, the day or the month.
type DateOrder int

const (
	// DatesAuto learns the order from the answer's dates that can only be read one way (25/03/2015,
	// 07.01.2015, 03/25/2015). When those don't settle it, each date is read both ways and the
	// reading a source gives is kept.
	DatesAuto DateOrder = iota
	DayFirst
	MonthFirst
)

// settleDates reads each date like 07/01/2015 one way when the order is known: from order, or else
// from the dates that show it beyond doubt, if they all agree. A date it can't settle keeps Other,
// and step 4 tries both readings.
func settleDates(ns []Number, order DateOrder) []Number {
	if order == DatesAuto {
		shown := map[DateOrder]int{}
		for _, n := range ns {
			shown[n.dateOrder]++
		}
		switch {
		case shown[DayFirst] > 0 && shown[MonthFirst] == 0:
			order = DayFirst
		case shown[MonthFirst] > 0 && shown[DayFirst] == 0:
			order = MonthFirst
		}
	}
	for i, n := range ns {
		switch {
		case n.Kind != Date || n.Other == nil:
		case order == DayFirst:
			ns[i].Other = nil
		case order == MonthFirst:
			ns[i] = n.reading(*n.Other)
		}
	}
	return ns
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
