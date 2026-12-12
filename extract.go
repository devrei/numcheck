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
	Decimals int     `json:"decimals"` // digits shown after the point: 1.43 has 2
	Kind     Kind    `json:"kind"`
	Unit     string  `json:"unit,omitempty"`   // "£", "p", "kWh", ...
	Approx   bool    `json:"approx,omitempty"` // "about", "roughly", "~" just before it
}

// Space that may sit between a number and its unit, including the no-break spaces models write.
const sp = `[ \x{00A0}\x{202F}]?`

var (
	dateRe = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	numRe  = regexp.MustCompile(
		`([£$€])?` + // currency before
			`(\d{1,3}(?:,\d{3})+|\d+)(?:\.(\d+))?` + // digits, with or without thousands commas
			`(?::(\d{2}))?` + // minutes, for "16:00"
			`(?:` + sp + `(%|percent\b|a\.m\.|p\.m\.|am\b|pm\b|kWh\b|Wh\b|kW\b|W\b|pence\b|p\b))?`)
	// A range dash between two numbers: "4-7 p.m.", "4‑7" (U+2011), "4–7".
	rangeRe  = regexp.MustCompile(`^` + sp + `[-\x{2010}\x{2011}\x{2013}\x{2014}]` + sp + `$`)
	approxRe = regexp.MustCompile(`(?i)(?:about|around|roughly|approximately|nearly|almost|some|~|≈)\s*$`)
)

// Extract finds the numbers in text, in order.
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

	for _, m := range numRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := m[0], m[1]
		if inDate(start) || !boundary(text, start, digitsEnd(text, m)) {
			continue
		}
		n := Number{Text: text[start:end], Start: start, End: end, Kind: Plain}
		whole := strings.ReplaceAll(sub(text, m, 2), ",", "")
		frac := sub(text, m, 3)
		n.Decimals = len(frac)
		num := whole
		if frac != "" {
			num += "." + frac
		}
		n.Value, _ = strconv.ParseFloat(num, 64)

		cur, minutes, unit := sub(text, m, 1), sub(text, m, 4), sub(text, m, 5)
		switch {
		case cur != "":
			n.Kind, n.Unit = Money, cur
		case unit == "%" || unit == "percent":
			n.Kind = Percent
		case unit == "p" || unit == "pence":
			n.Kind, n.Unit = Money, "p"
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
		}
		n.Approx = approxRe.MatchString(text[:start])
		out = append(out, n)
	}

	sortByStart(out)
	shareRanges(text, out)
	return out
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
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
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

// digitsEnd is where the digits (and minutes) of a match end, before any unit.
func digitsEnd(text string, m []int) int {
	end := m[5]
	if m[7] > 0 {
		end = m[7]
	}
	if m[9] > 0 {
		end = m[9]
	}
	if m[11] > 0 {
		return m[1] // a unit follows: check the boundary after it instead
	}
	return end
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
