package numcheck

// Step 1: find the numbers in a text, and record how each is written.

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind says how a number is written, which decides what it may be compared with.
type Kind string

const (
	Plain    Kind = "plain"
	Percent  Kind = "percent"
	Money    Kind = "money"
	Time     Kind = "time"     // an hour of the day: "16:00", "4 p.m."; Value is the hour, 0-24
	Date     Kind = "date"     // "2015-01-07"; compared by its ISO form, Value is 0
	Share    Kind = "share"    // a fraction, 0-1, that an answer may write as a percentage; only in sources
	Multiple Kind = "multiple" // a multiple: "twice as much", "3 times more", "2倍" (fractions.go)
)

// Number is one number found in a text.
type Number struct {
	Text     string  `json:"text"`  // as written, with its symbol and unit
	Start    int     `json:"start"` // byte offsets into the text
	End      int     `json:"end"`
	Value    float64 `json:"value"`
	Decimals int     `json:"decimals"` // digits shown after the decimal mark: 1.43 has 2
	Kind     Kind    `json:"kind"`
	Role     Role    `json:"role,omitempty"`     // identifier for a code like "A-1043" (identifiers.go), position for a date or time (positions.go); empty for a quantity
	ISO      string  `json:"iso,omitempty"`      // a position's ISO 8601 form: "2015-01-07", "16:00", "14:30:15"
	Unit     string  `json:"unit,omitempty"`     // "£", "€", "p", "kWh", ...
	Approx   bool    `json:"approx,omitempty"`   // "about", "roughly", "~" just before it; always for fractions in words
	Signed   bool    `json:"signed,omitempty"`   // written with a sign: "-5%", "+5%", "minus 3" (sign.go); Value carries it
	Brackets bool    `json:"brackets,omitempty"` // money in round brackets, as accounts write a loss: "(£12)"; Value stays positive (sign.go)
	Words    bool    `json:"words,omitempty"`    // written in words or parts ("a third", "twice", "3分の1"); Value is what they mean

	// DecimalComma: the number is read with a decimal comma, "1,5" or "1.234,56".
	DecimalComma bool `json:"decimal_comma,omitempty"`
	// Scale is the large-number word or unit written after the digits, if any: 1e6 for "1.5 million",
	// 1e4 for "3.5만" (scale.go). Value already includes it; rounding is to the last digit times Scale.
	Scale float64 `json:"scale,omitempty"`
	// Other is the other way to read a number like "1,234" or "1.234", which English and German
	// read differently. Value holds the English reading; Check decides which one the answer means.
	Other *Reading `json:"other,omitempty"`

	shows     decimalMark // the decimal mark the number shows beyond doubt, if any
	dateOrder DateOrder   // for a date in numbers, the order it shows beyond doubt (dates.go); DatesAuto if none
	cjkUnit   bool        // Scale comes from a Chinese, Japanese or Korean unit, so smaller parts may follow
	nouns     [2]string   // for a plain whole number, the words after it, lower case: "passengers" (count.go)
}

// Space that may sit between a number and its unit, including the no-break spaces models write.
const sp = `[ \x{00A0}\x{202F}]?`

const (
	// Digits, in the order they are tried:
	//   - Indian grouping: 1,00,000
	//   - groups of three split by plain spaces, only where that can't be two numbers: two or more
	//     groups (1 234 567), one group before a decimal comma (1 234,5), or one group starting with
	//     0, which can't start a number of its own (5 000). "3 120" stays two numbers.
	//   - groups of three split by , . ' ’ or a no-break space, with an optional decimal part:
	//     1,234.56, 1.234,56, 1 234,56 (no-break), 1'234.56
	//   - plain digits with an optional decimal part after a point or comma: 1.5, 1,5
	digits = `\d{1,2}(?:,\d{2})+,\d{3}` +
		`|\d{1,3}(?: \d{3}){2,}(?:[.,]\d+)?|\d{1,3} \d{3},\d+|\d{1,3} 0\d{2}` +
		`|\d{1,3}(?:[,.'’\x{00A0}\x{202F}]\d{3})+(?:[.,]\d+)?` +
		`|\d+(?:[.,]\d+)?`
)

var (
	numRe = regexp.MustCompile(numPattern(true, true))
	// readings tries numbers at a position in this order: with a scale word and a unit, without
	// the scale word, without either. The first whose end stands on its own is kept: in "299 Kč"
	// the scale word "k" would run into "č", so the number is read again, as 299 in Kč.
	readingsAt = []*regexp.Regexp{
		regexp.MustCompile(`^` + numPattern(true, true)),
		regexp.MustCompile(`^` + numPattern(false, true)),
		regexp.MustCompile(`^` + numPattern(false, false)),
	}
	// A range dash between two numbers: "4-7 p.m.", "4‑7" (U+2011), "4–7".
	rangeRe = regexp.MustCompile(`^` + sp + `[-\x{2010}\x{2011}\x{2013}\x{2014}]` + sp + `$`)
	group   = func(name string) int { return numRe.SubexpIndex(name) }
)

// never matches anything; it stands in for a group a reading leaves out, so every reading has
// the same groups in the same places.
const never = `[^\x00-\x{10FFFF}]`

// numPattern is the regular expression for one number, with or without the scale and unit groups.
func numPattern(withScale, withUnit bool) string {
	scale, unit := scalePattern, `%|`+alternation(percentWords)+`|`+alternation(clockWords)+
		`|a\.m\.|p\.m\.|A\.M\.|P\.M\.|am\b|pm\b|AM\b|PM\b|kWh\b|Wh\b|kW\b|W\b|pence\b|p\b|`+currencyAfterPattern+
		`|倍|배|×|x\b|-?fach\b|割|成|-?`+alternation(timesWords) // multiples and tenths (fractions.go)
	if !withScale {
		scale = never
	}
	if !withUnit {
		unit = never
	}
	return `(?:(?P<cur>` + currencyBeforePattern + sp + `)|(?P<pct>%))?` + // currency or percent before
		`(?P<num>` + digits + `)` +
		`(?:[:h](?P<min>\d{2}))?` + // minutes: "16:00", French "16h30"
		`(?:` + sp + `(?P<scale>` + scale + `))?` + // "million", "lakh", "만" (scale.go)
		`(?:` + sp + `(?P<unit>` + unit + `))?` // percent, clock, energy, currency (currency.go)
}

// Extract finds the numbers in text, in order. A number like "1,234" that could be read two ways
// is given in its English reading, with the other in Other; see Check. Digits of any script count
// (normalize.go); Start, End and Text refer to text as given.
func Extract(text string) []Number {
	norm := normalize(text)
	ns := extractASCII(norm.text)
	for i := range ns {
		ns[i].Start, ns[i].End = norm.original(ns[i].Start), norm.original(ns[i].End)
		ns[i].Text = text[ns[i].Start:ns[i].End]
	}
	return ns
}

// extractASCII finds the numbers in a text whose digits are already 0-9.
func extractASCII(text string) []Number {
	out, taken := isoPositions(text)            // "2015-01-07", "2015-01-07T16:00:00Z", "14:30:15" (positions.go)
	taken = append(taken, listMarkers(text)...) // "1." "2." in a numbered list (markdown.go)

	gCur, gPct, gNum, gMin, gScale, gUnit := group("cur"), group("pct"), group("num"), group("min"), group("scale"), group("unit")
	for _, found := range numRe.FindAllStringIndex(text, -1) {
		m := readingAt(text, found[0], gNum, gMin, gScale, gUnit)
		if m == nil || inside(taken, m[0]) {
			continue
		}
		start, end := m[0], m[1]
		n := Number{Text: text[start:end], Start: start, End: end, Kind: Plain}
		n.setDigits(sub(text, m, gNum))

		cur, pct, minutes, unit := strings.TrimSpace(sub(text, m, gCur)), sub(text, m, gPct), sub(text, m, gMin), sub(text, m, gUnit)
		lead, _ := tail(text, start) // where words before the number are looked for
		switch {
		case timesUnit(&n, unit, text[end:]): // "2倍", "3 times more", "3割"
			money := cur != "" && n.Kind != Percent // "$100 times the number of passengers": an amount, not a multiple
			if money {
				n.Kind, n.Unit = Money, currencyBefore[cur]
			}
			if money || (n.Kind != Multiple && contains(timesWords, unit)) {
				// "3 times a week" counts; the number is just the 3
				n.End = start + len(strings.TrimRight(text[start:m[2*gUnit]], " \u00a0"))
				n.Text = text[start:n.End]
			}
		case cur != "":
			n.Kind, n.Unit = Money, currencyBefore[cur]
		case pct != "" || unit == "%" || isPercentWord(unit) || percentBeforeRe.MatchString(lead):
			n.Kind = Percent
		case isClockWord(unit) && hoursNotClock(unit, text[end:]):
			n.Unit = "h" // "3시간": three hours, not three o'clock
		case isClockWord(unit):
			n.Kind = Time
			if afternoonBeforeRe.MatchString(lead) {
				n.Value = clockHour(n.Value, "p.m.") // "오후 4시"
			}
		case unit == "p" || unit == "pence":
			n.Kind, n.Unit = Money, "p"
		case currencyAfter[unit] != "":
			n.Kind, n.Unit = Money, currencyAfter[unit]
		case isClock(unit):
			n.Kind = Time
			n.Value = clockHour(n.Value, unit)
		case minutes != "":
			n.Kind = Time
		case unit != "":
			n.Unit = unit
		}
		n.settleMoney() // "$1,000" is not $1.000
		if word := sub(text, m, gScale); word != "" {
			factor, cjk := scaleOf(word, n.Kind == Money)
			switch {
			case factor > 0:
				n.Value *= factor
				n.Scale, n.cjkUnit = factor, cjk
				if n.Other != nil {
					n.Other.Value *= factor
				}
			case n.Unit == "":
				n.Unit = strings.TrimSpace(word) // "5 m": metres, not millions
			}
		}
		if minutes != "" && n.Kind == Time {
			mins, _ := strconv.Atoi(minutes)
			n.Value += float64(mins) / 60
			n.Other = nil
		}
		n.Approx = hedged(lead, text[end:])
		out = append(out, n)
	}

	out = withoutOverlaps(out, wordNumbers(text)) // "a third", "twice as", "3分の1"
	sortByStart(out)
	out = joinSpaceGroup(text, out)
	shareRanges(text, out)
	out = withSigns(text, mergeUnitParts(text, out)) // "-5%", "minus 3" (sign.go)
	inBrackets(text, out)                            // "(£12)" (sign.go)
	withPositions(out)                               // dates and times: Role Position, ISO form
	withNouns(text, out)                             // "2 passengers" (count.go)
	return identifiers(text, out)                    // "A-1043", "#1043" (identifiers.go)
}

// readingAt reads the number starting at start, trying readingsAt in order, and returns the
// first match whose ends stand on their own (see boundary), with offsets into text; nil if none.
func readingAt(text string, start, gNum, gMin, gScale, gUnit int) []int {
	for _, re := range readingsAt {
		m := re.FindStringSubmatchIndex(text[start:])
		if m == nil {
			continue
		}
		for i := range m {
			if m[i] >= 0 {
				m[i] += start
			}
		}
		end := m[2*gNum+1] // where the number's last part ends, for the boundary check
		if m[2*gMin] >= 0 {
			end = m[2*gMin+1]
		}
		if m[2*gScale] >= 0 {
			end = m[2*gScale+1]
			if _, cjk := scaleOf(text[m[2*gScale]:m[2*gScale+1]], false); cjk {
				// A Chinese, Japanese or Korean unit ends a part, and the next part may follow at
				// once ("1億2000万円"), so only the start is checked.
				end = len(text)
			}
		}
		if m[2*gUnit] >= 0 {
			end = m[1]
		}
		if boundary(text, m[0], end) {
			return m
		}
	}
	return nil
}

// joinSpaceGroup joins a number written with one plain space between thousands when a unit or
// currency follows: "1 500 ₽" is 1500 roubles, as Russian, Polish and French often write it. Without
// a unit ("3 120") the two stay apart: they may well be two numbers.
func joinSpaceGroup(text string, ns []Number) []Number {
	var out []Number
	for _, n := range ns {
		if len(out) > 0 {
			a := out[len(out)-1]
			if text[a.End:n.Start] == " " && a.Kind == Plain && a.Unit == "" && a.Other == nil &&
				onlyDigits(a.Text, 1, 3) && leadingDigits(n.Text) == 3 && n.Scale == 0 && n.Other == nil &&
				(n.Kind == Money || n.Kind == Percent || n.Unit != "") {
				n.Value += a.Value * 1000
				n.Start, n.Text = a.Start, text[a.Start:n.End]
				n.Approx = n.Approx || a.Approx
				out[len(out)-1] = n
				continue
			}
		}
		out = append(out, n)
	}
	return out
}

// onlyDigits reports whether s is between min and max ASCII digits and nothing else.
func onlyDigits(s string, min, max int) bool {
	return len(s) >= min && len(s) <= max && leadingDigits(s) == len(s)
}

// leadingDigits counts the ASCII digits s starts with.
func leadingDigits(s string) int {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}

// shareRanges gives the first number of a range the second one's kind: in "4-7 p.m." the 4 is
// also p.m., and in "30-40%" the 30 is also a percentage. "about" before a range covers both ends.
func shareRanges(text string, ns []Number) {
	for i := 0; i+1 < len(ns); i++ {
		a, b := &ns[i], &ns[i+1]
		if a.Kind != Plain || a.Unit != "" || !rangeRe.MatchString(text[a.End:b.Start]) {
			continue
		}
		switch b.Kind {
		case Time:
			if u := clockUnit(b.Text); u != "" {
				a.Kind, a.Value = Time, clockHour(a.Value, u)
			} else if strings.Contains(b.Text, ":") {
				a.Kind = Time
			}
		case Percent:
			a.Kind, a.Unit = b.Kind, b.Unit
		case Money:
			// "2–5 €", "10-15p" share the currency; before the number it would be written twice,
			// "$2–$500" or "$2–500", so "Option 2 - $500" is no range.
			if b.Unit == "p" || unitAfter(*b) {
				a.Kind, a.Unit = b.Kind, b.Unit
			}
		case Plain:
			a.Unit = b.Unit
		}
		b.Approx = b.Approx || a.Approx
	}
}

// isClock says whether unit marks a time of day: "a.m.", "pm", "PM" (lower or upper case).
func isClock(unit string) bool {
	switch strings.ToLower(unit) {
	case "a.m.", "p.m.", "am", "pm":
		return true
	}
	return false
}

func clockUnit(s string) string {
	for _, u := range []string{"a.m.", "p.m.", "am", "pm"} {
		if strings.HasSuffix(strings.ToLower(s), u) {
			return u
		}
	}
	return ""
}

// clockHour turns 4 p.m. into 16 and 12 a.m. into 0.
func clockHour(h float64, unit string) float64 {
	pm := strings.HasPrefix(strings.ToLower(unit), "p")
	switch {
	case pm && h < 12:
		return h + 12
	case !pm && h == 12:
		return 0
	}
	return h
}

// boundary reports whether text[start:end] stands on its own rather than inside a word or a
// longer code: "A4", "x2", "v1.2.3" and "2015-01" are not numbers here.
func boundary(text string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(text[:start])
		if wordLetter(r) || unicode.IsDigit(r) || r == '.' || r == '_' {
			return false
		}
	}
	if end < len(text) {
		r, _ := utf8.DecodeRuneInString(text[end:])
		if wordLetter(r) || unicode.IsDigit(r) || r == '_' {
			return false
		}
		if r == '.' && end+1 < len(text) {
			if r2, _ := utf8.DecodeRuneInString(text[end+1:]); unicode.IsDigit(r2) {
				return false
			}
		}
	}
	return true
}

// unspacedScripts write words without spaces between them, so a number may touch letters on either
// side: "約41%", "12,000원입니다", "ประมาณ41%", "3個".
var unspacedScripts = []*unicode.RangeTable{
	unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul,
	unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar,
}

// wordLetter reports whether r would make a number touching it part of a word ("A4", "x2").
func wordLetter(r rune) bool {
	return unicode.IsLetter(r) && !unicode.In(r, unspacedScripts...)
}

func sub(text string, m []int, g int) string {
	if m[2*g] < 0 {
		return ""
	}
	return text[m[2*g]:m[2*g+1]]
}

func sortByStart(ns []Number) {
	slices.SortStableFunc(ns, func(a, b Number) int { return a.Start - b.Start })
}
