// Package numcheck checks the numbers in an AI answer against the tool results the model was given.
package numcheck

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
	// Other is the other way to read a number like "1,234" or "1.234", which English and German
	// read differently. Value holds the English reading; Check decides which one the answer means.
	Other *Reading `json:"other,omitempty"`

	style byte // the decimal mark the number shows beyond doubt: '.', ',' or 0
}

// Reading is one way to read a number's digits.
type Reading struct {
	Value        float64 `json:"value"`
	Decimals     int     `json:"decimals"`
	DecimalComma bool    `json:"decimal_comma,omitempty"`
}

// Space that may sit between a number and its unit, including the no-break spaces models write.
const sp = `[ \x{00A0}\x{202F}]?`

// Currencies a number may carry, as symbols or ISO 4217 codes, before or after it.
var currencies = map[string]string{
	"£": "£", "$": "$", "€": "€", "₱": "₱", "₩": "₩", "¥": "¥", "₹": "₹", "R$": "R$",
	"GBP": "£", "USD": "$", "EUR": "€", "PHP": "₱", "KRW": "₩", "JPY": "¥", "CNY": "CN¥", "INR": "₹", "BRL": "R$",
	"원": "₩",
}

const (
	symbols = `R\$|[£$€₱₩¥₹]`
	codes   = `(?:GBP|USD|EUR|PHP|KRW|JPY|CNY|INR|BRL)`
	// Digits: Indian grouping (1,00,000); groups of three split by , . ' ’ or a no-break space,
	// with an optional decimal part (1,234.56, 1.234,56, 1 234,56, 1'234.56); or plain digits with
	// an optional decimal part after a point or comma (1.5, 1,5).
	digits = `\d{1,2}(?:,\d{2})+,\d{3}|\d{1,3}(?:[,.'’\x{00A0}\x{202F}]\d{3})+(?:[.,]\d+)?|\d+(?:[.,]\d+)?`
)

var (
	dateRe = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	numRe  = regexp.MustCompile(
		`(?:(?P<cur>` + symbols + `|` + codes + ` ?)|(?P<pct>%))?` + // currency or percent before
			`(?P<num>` + digits + `)` +
			`(?::(?P<min>\d{2}))?` + // minutes, for "16:00"
			`(?:` + sp + `(?P<unit>%|percent\b|a\.m\.|p\.m\.|am\b|pm\b|kWh\b|Wh\b|kW\b|W\b|pence\b|p\b|` + symbols + `|` + codes + `\b|원))?`)
	// A range dash between two numbers: "4-7 p.m.", "4‑7" (U+2011), "4–7".
	rangeRe  = regexp.MustCompile(`^` + sp + `[-\x{2010}\x{2011}\x{2013}\x{2014}]` + sp + `$`)
	approxRe = regexp.MustCompile(`(?i)(?:about|around|roughly|approximately|nearly|almost|some|~|≈)\s*$`)
	group    = func(name string) int { return numRe.SubexpIndex(name) }
)

// Extract finds the numbers in text, in order. A number like "1,234" that could be read two ways
// is given in its English reading, with the other in Other; see Check.
func Extract(text string) []Number {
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

	gCur, gPct, gNum, gMin, gUnit := group("cur"), group("pct"), group("num"), group("min"), group("unit")
	for _, m := range numRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := m[0], m[1]
		digitsEnd := m[2*gNum+1]
		if m[2*gMin] >= 0 {
			digitsEnd = m[2*gMin+1]
		}
		if m[2*gUnit] >= 0 {
			digitsEnd = end // a unit follows: check the boundary after it instead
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
		case pct != "" || unit == "%" || unit == "percent":
			n.Kind = Percent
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
		if minutes != "" && n.Kind == Time {
			mins, _ := strconv.Atoi(minutes)
			n.Value += float64(mins) / 60
			n.Other = nil
		}
		n.Approx = approxRe.MatchString(text[:start])
		out = append(out, n)
	}

	sortByStart(out)
	shareRanges(text, out)
	return out
}

// setDigits reads a number's digits, which may use a decimal point or comma and group thousands
// with commas, points, apostrophes or no-break spaces.
func (n *Number) setDigits(s string) {
	s = strings.NewReplacer("'", "", "’", "", "\u00a0", "", "\u202f", "").Replace(s)
	commas, points := strings.Count(s, ","), strings.Count(s, ".")
	read := func(decimal string) Reading {
		grouping := ","
		if decimal == "," {
			grouping = "."
		}
		t := strings.ReplaceAll(s, grouping, "")
		r := Reading{DecimalComma: decimal == ","}
		if i := strings.Index(t, decimal); i >= 0 {
			r.Decimals = len(t) - i - 1
			t = t[:i] + "." + t[i+1:]
		}
		r.Value, _ = strconv.ParseFloat(t, 64)
		return r
	}
	// One mark with three digits after it and one to three before ("1,234", "1.234"): a thousands
	// group in one language, a decimal part in the other. Anything else says which mark is decimal.
	oneGroup := func(mark string) bool {
		i := strings.Index(s, mark)
		return len(s)-i-1 == 3 && i >= 1 && i <= 3 && s[0] != '0'
	}
	var r Reading
	switch {
	case commas > 0 && points > 0: // the later mark is the decimal one
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			r, n.style = read(","), ','
		} else {
			r, n.style = read("."), '.'
		}
	case commas > 1: // 1,234,567 or 1,00,000
		r, n.style = read("."), '.'
	case points > 1: // 1.234.567
		r, n.style = read(","), ','
	case commas == 1 && oneGroup(","):
		r = read(".")
		o := read(",")
		n.Other = &o
	case points == 1 && oneGroup("."):
		r = read(".")
		o := read(",")
		n.Other = &o
	case commas == 1:
		r, n.style = read(","), ','
	case points == 1:
		r, n.style = read("."), '.'
	default:
		r = read(".")
	}
	n.Value, n.Decimals, n.DecimalComma = r.Value, r.Decimals, r.DecimalComma
}

// reading gives n read the other way, for a number like "1,234".
func (n Number) reading(r Reading) Number {
	n.Other = nil
	n.Value, n.Decimals, n.DecimalComma = r.Value, r.Decimals, r.DecimalComma
	return n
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
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '_' {
			return false
		}
	}
	if end < len(text) {
		r, _ := utf8.DecodeRuneInString(text[end:])
		// Korean, Chinese and Japanese write particles and counters right after a number
		// ("12,000원입니다", "3個"), so those scripts may follow it.
		if (unicode.IsLetter(r) && !unicode.In(r, unicode.Hangul, unicode.Han, unicode.Hiragana, unicode.Katakana)) || unicode.IsDigit(r) || r == '_' {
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

func sub(text string, m []int, g int) string {
	if m[2*g] < 0 {
		return ""
	}
	return text[m[2*g]:m[2*g+1]]
}

func sortByStart(ns []Number) {
	slices.SortStableFunc(ns, func(a, b Number) int { return a.Start - b.Start })
}
