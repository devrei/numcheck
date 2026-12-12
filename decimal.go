package numcheck

// Step 2: settle numbers that two languages read differently.
//
// "1,234" is one thousand two hundred and thirty-four in English and one point two three four in
// German; "1.234" is the reverse. A number with one comma or point followed by exactly three digits
// is read both ways (Number.Other holds the second reading). Every other form says which mark is the
// decimal one: "1,5" (comma: a thousands group always has three digits), "1.234,56" (the later mark
// is decimal), "1,234,567" (a mark used twice groups thousands).
//
// settle then uses the numbers that show their mark beyond doubt to read the doubtful ones, unless
// Options.Decimal names the mark. What it can't settle goes to step 4 with both readings.

import (
	"strconv"
	"strings"
)

// Decimal is the mark an answer uses for decimals, which decides how "1,234" and "1.234" are read.
type Decimal int

const (
	// DecimalAuto learns the mark from the answer's numbers that can only be read one way ("1,5",
	// "1.234,56", "1,234.56"). When those don't settle it, each number like "1,234" is read both ways
	// and the reading a source gives is kept: a model may answer in a language nobody expected.
	DecimalAuto Decimal = iota
	DecimalPoint
	DecimalComma
)

// decimalMark is the mark a number shows, beyond doubt, as its decimal one.
type decimalMark byte

const (
	markUnknown decimalMark = 0   // no mark, or one that could be either ("1,234")
	markPoint   decimalMark = '.' // "1.5", "1,234.5", "1,234,567"
	markComma   decimalMark = ',' // "1,5", "1.234,5", "1.234.567"
)

// Reading is one way to read a number's digits: "1,234" as 1.234, or for a date like 07/01/2015,
// month first (ISO "2015-07-01"; see dates.go).
type Reading struct {
	Value        float64 `json:"value"`
	Decimals     int     `json:"decimals"`
	DecimalComma bool    `json:"decimal_comma,omitempty"`
	ISO          string  `json:"iso,omitempty"`
}

// setDigits reads a number's digits, which may use a decimal point or comma and group thousands
// with commas, points, apostrophes or no-break spaces.
func (n *Number) setDigits(s string) {
	s = strings.NewReplacer("'", "", "’", "", "\u00a0", "", "\u202f", "", " ", "").Replace(s)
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
			r, n.shows = read(","), markComma
		} else {
			r, n.shows = read("."), markPoint
		}
	case commas > 1: // 1,234,567 or 1,00,000
		r, n.shows = read("."), markPoint
	case points > 1: // 1.234.567
		r, n.shows = read(","), markComma
	case commas == 1 && oneGroup(","):
		r = read(".")
		o := read(",")
		n.Other = &o
	case points == 1 && oneGroup("."):
		r = read(".")
		o := read(",")
		n.Other = &o
	case commas == 1:
		r, n.shows = read(","), markComma
	case points == 1:
		r, n.shows = read("."), markPoint
	default:
		r = read(".")
	}
	n.Value, n.Decimals, n.DecimalComma = r.Value, r.Decimals, r.DecimalComma
}

// settleMoney reads a doubtful amount of money, "$1,000" or "€1.234", the one way it can be meant:
// no currency numcheck reads has three decimal places (the Kuwaiti dinar has, so one added later may
// need this checked), so the reading with three is dropped. The number then shows its decimal mark,
// which settles other doubtful numbers in the answer.
func (n *Number) settleMoney() {
	if n.Kind != Money || n.Other == nil {
		return
	}
	switch {
	case n.Decimals == 3:
		*n = n.reading(*n.Other)
	case n.Other.Decimals == 3:
		n.Other = nil
	default:
		return
	}
	n.shows = markPoint
	if n.DecimalComma {
		n.shows = markComma
	}
}

// reading gives n read the other way, for a number like "1,234" or a date like 07/01/2015.
func (n Number) reading(r Reading) Number {
	n.Other = nil
	n.Value, n.Decimals, n.DecimalComma, n.ISO = r.Value, r.Decimals, r.DecimalComma, r.ISO
	return n
}

// readingNow is the reading n has: what Other holds for the reading not used.
func (n Number) readingNow() Reading {
	return Reading{n.Value, n.Decimals, n.DecimalComma, n.ISO}
}

// settle reads each doubtful number ("1,234") one way when the decimal mark is known: from d, or
// else from the numbers that show their mark beyond doubt, if they all agree. A number it can't
// settle keeps Other, and step 4 tries both readings.
func settle(ns []Number, d Decimal) []Number {
	if d == DecimalAuto {
		points, commas := 0, 0
		for _, n := range ns {
			switch n.shows {
			case markPoint:
				points++
			case markComma:
				commas++
			}
		}
		switch {
		case points > 0 && commas == 0:
			d = DecimalPoint
		case commas > 0 && points == 0:
			d = DecimalComma
		}
	}
	for i, n := range ns {
		switch {
		case n.Other == nil || n.Kind == Date: // a date's two readings are settled in dates.go
		case d == DecimalPoint:
			ns[i].Other = nil
		case d == DecimalComma:
			ns[i] = n.reading(*n.Other)
		}
	}
	return ns
}
