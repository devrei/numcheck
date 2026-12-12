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
	Plain   Kind = "plain"
	Percent Kind = "percent"
	Money   Kind = "money"
	Time    Kind = "time"  // an hour of the day: "16:00", "4 p.m."; Value is the hour, 0-24
	Date    Kind = "date"  // "2015-01-07"; compared as text, Value is 0
	Share   Kind = "share" // a fraction, 0-1, that an answer may write as a percentage; only in sources
)

// Number is one number found in a text.
type Number struct {
	Text     string  `json:"text"`  // as written, with its symbol and unit
	Start    int     `json:"start"` // byte offsets into the text
	End      int     `json:"end"`
	Value    float64 `json:"value"`
	Decimals int     `json:"decimals"` // digits shown after the decimal mark: 1.43 has 2
	Kind     Kind    `json:"kind"`
	Unit     string  `json:"unit,omitempty"`   // "£", "€", "p", "kWh", ...
	Approx   bool    `json:"approx,omitempty"` // "about", "roughly", "~" just before it

	// DecimalComma: the number is read with a decimal comma, "1,5" or "1.234,56".
	DecimalComma bool `json:"decimal_comma,omitempty"`
	// Scale is the large-number word or unit written after the digits, if any: 1e6 for "1.5 million",
	// 1e4 for "3.5만" (scale.go). Value already includes it; rounding is to the last digit times Scale.
	Scale float64 `json:"scale,omitempty"`
	// Other is the other way to read a number like "1,234" or "1.234", which English and German
	// read differently. Value holds the English reading; Check decides which one the answer means.
	Other *Reading `json:"other,omitempty"`

	shows   decimalMark // the decimal mark the number shows beyond doubt, if any
	cjkUnit bool        // Scale comes from a Chinese, Japanese or Korean unit, so smaller parts may follow
}

// Space that may sit between a number and its unit, including the no-break spaces models write.
const sp = `[ \x{00A0}\x{202F}]?`

// Currencies a number may carry, as symbols or ISO 4217 codes, before or after it.
var currencies = map[string]string{
	"£": "£", "$": "$", "€": "€", "₱": "₱", "₩": "₩", "¥": "¥", "₹": "₹", "R$": "R$",
	"GBP": "£", "USD": "$", "EUR": "€", "PHP": "₱", "KRW": "₩", "JPY": "¥", "CNY": "CN¥", "INR": "₹", "BRL": "R$",
	"원": "₩", "円": "¥", "元": "CN¥",
}

const (
	symbols = `R\$|[£$€₱₩¥₹]`
	codes   = `(?:GBP|USD|EUR|PHP|KRW|JPY|CNY|INR|BRL)`
	// Digits, in the order they are tried:
	//   - Indian grouping: 1,00,000
	//   - groups of three split by plain spaces, only where that can't be two numbers: two or more
	//     groups (1 234 567), or one group before a decimal comma (1 234,5). "3 120" stays two numbers.
	//   - groups of three split by , . ' ’ or a no-break space, with an optional decimal part:
	//     1,234.56, 1.234,56, 1 234,56 (no-break), 1'234.56
	//   - plain digits with an optional decimal part after a point or comma: 1.5, 1,5
	digits = `\d{1,2}(?:,\d{2})+,\d{3}` +
		`|\d{1,3}(?: \d{3}){2,}(?:[.,]\d+)?|\d{1,3} \d{3},\d+` +
		`|\d{1,3}(?:[,.'’\x{00A0}\x{202F}]\d{3})+(?:[.,]\d+)?` +
		`|\d+(?:[.,]\d+)?`
)

var (
	dateRe = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	numRe  = regexp.MustCompile(
		`(?:(?P<cur>` + symbols + `|` + codes + ` ?)|(?P<pct>%))?` + // currency or percent before
			`(?P<num>` + digits + `)` +
			`(?:[:h](?P<min>\d{2}))?` + // minutes: "16:00", French "16h30"
			`(?:` + sp + `(?P<scale>` + scalePattern + `))?` + // "million", "lakh", "만" (scale.go)
			`(?:` + sp + `(?P<unit>%|` + alternation(percentWords) + `|` + alternation(clockWords) + `|a\.m\.|p\.m\.|am\b|pm\b|kWh\b|Wh\b|kW\b|W\b|pence\b|p\b|` + symbols + `|` + codes + `\b|원|円|元))?`)
	// A range dash between two numbers: "4-7 p.m.", "4‑7" (U+2011), "4–7".
	rangeRe = regexp.MustCompile(`^` + sp + `[-\x{2010}\x{2011}\x{2013}\x{2014}]` + sp + `$`)
	group   = func(name string) int { return numRe.SubexpIndex(name) }
)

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
	var out []Number
	dates := dateRe.FindAllStringIndex(text, -1)
	inDate := func(i int) bool {
		for _, d := range dates {
			if i >= d[0] && i < d[1] {
				return true
			}
		}
		return false
	}
	for _, d := range dates {
		if !boundary(text, d[0], d[1]) {
			continue
		}
		out = append(out, Number{Text: text[d[0]:d[1]], Start: d[0], End: d[1], Kind: Date})
	}

	gCur, gPct, gNum, gMin, gScale, gUnit := group("cur"), group("pct"), group("num"), group("min"), group("scale"), group("unit")
	for _, m := range numRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := m[0], m[1]
		digitsEnd := m[2*gNum+1]
		if m[2*gMin] >= 0 {
			digitsEnd = m[2*gMin+1]
		}
		if m[2*gScale] >= 0 {
			digitsEnd = m[2*gScale+1]
		}
		if m[2*gUnit] >= 0 {
			digitsEnd = end // a unit follows: check the boundary after it instead
		}
		if m[2*gScale] >= 0 {
			if _, cjk := scaleOf(sub(text, m, gScale), false); cjk {
				// A Chinese, Japanese or Korean unit ends a part, and the next part may follow at
				// once ("1億2000万円"), so only the start is checked.
				digitsEnd = len(text)
			}
		}
		if inDate(start) || !boundary(text, start, digitsEnd) {
			continue
		}
		n := Number{Text: text[start:end], Start: start, End: end, Kind: Plain}
		n.setDigits(sub(text, m, gNum))

		cur, pct, minutes, unit := strings.TrimSpace(sub(text, m, gCur)), sub(text, m, gPct), sub(text, m, gMin), sub(text, m, gUnit)
		switch {
		case cur != "":
			n.Kind, n.Unit = Money, currencies[cur]
		case pct != "" || unit == "%" || isPercentWord(unit) || percentBeforeRe.MatchString(text[:start]):
			n.Kind = Percent
		case isClockWord(unit) && hoursNotClock(unit, text[end:]):
			n.Unit = "h" // "3시간": three hours, not three o'clock
		case isClockWord(unit):
			n.Kind = Time
			if afternoonBeforeRe.MatchString(text[:start]) {
				n.Value = clockHour(n.Value, "p.m.") // "오후 4시"
			}
		case unit == "p" || unit == "pence":
			n.Kind, n.Unit = Money, "p"
		case currencies[unit] != "":
			n.Kind, n.Unit = Money, currencies[unit]
		case isClock(unit):
			n.Kind = Time
			n.Value = clockHour(n.Value, unit)
		case minutes != "":
			n.Kind = Time
		case unit != "":
			n.Unit = unit
		}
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
		n.Approx = hedged(text[:start], text[end:])
		out = append(out, n)
	}

	sortByStart(out)
	shareRanges(text, out)
	return mergeUnitParts(text, out)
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
		case Percent, Money:
			a.Kind, a.Unit = b.Kind, b.Unit
		case Plain:
			a.Unit = b.Unit
		}
		b.Approx = b.Approx || a.Approx
	}
}

func isClock(unit string) bool {
	return unit == "a.m." || unit == "p.m." || unit == "am" || unit == "pm"
}

func clockUnit(s string) string {
	for _, u := range []string{"a.m.", "p.m.", "am", "pm"} {
		if strings.HasSuffix(s, u) {
			return u
		}
	}
	return ""
}

// clockHour turns 4 p.m. into 16 and 12 a.m. into 0.
func clockHour(h float64, unit string) float64 {
	pm := strings.HasPrefix(unit, "p")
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
