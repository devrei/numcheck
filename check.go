package numcheck

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Status is what Check found for one number.
type Status string

const (
	Found    Status = "found"     // a source value gives it, once rounded the way the answer rounds it
	Near     Status = "near"      // within Tolerance of a source value, but not a rounding of it
	Derived  Status = "derived"   // no source value gives it, but two of them do: 1.43 kWh × 33p
	NotFound Status = "not_found" // nothing close; Match, if any, is the closest value
)

// Tolerance is how far (as a share of the source value) a number may be from it and still be near.
// An answer that hedges ("about", "roughly") gets ApproxTolerance instead.
const (
	Tolerance       = 0.05
	ApproxTolerance = 0.10
)

// Mark is one number in the answer and what Check found for it.
type Mark struct {
	Number
	Status Status `json:"status"`
	Match  *Match `json:"match,omitempty"`
	// Ambiguous: the number could be read two ways ("1,234") and nothing in the answer said which;
	// Number holds the reading used, Other the one not used.
	Ambiguous bool `json:"ambiguous,omitempty"`
}

// Match is the source value a number was compared with.
type Match struct {
	Value
	As  float64 `json:"as"`            // the source value in the answer's terms: 0.4127 as 41.27 for "41%"
	How string  `json:"how,omitempty"` // the conversion used, if any: "as a percentage", "pence as pounds"; for a derived number, the working: "1.43 kWh × 33p"

	// For a derived number: the second value and how the two were combined (Value is the first).
	Op   string `json:"op,omitempty"` // "×", "÷", "+", "−"
	With *Value `json:"with,omitempty"`
}

// Check marks every number in answer against the numbers in sources.
func Check(answer string, sources []Source) []Mark {
	return CheckWith(answer, sources, Options{})
}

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

// Options change how Check reads an answer. The zero value is the default.
type Options struct {
	Decimal Decimal
}

// CheckWith is Check with options.
func CheckWith(answer string, sources []Source, opts Options) []Mark {
	var values []Value
	for _, s := range sources {
		values = append(values, s.Values()...)
	}
	numbers := settle(Extract(answer), opts.Decimal)
	marks := make([]Mark, len(numbers))
	quoted := map[[2]string]bool{} // source values the answer quotes
	for i, n := range numbers {
		marks[i] = mark(n, values)
		if n.Other != nil { // still read two ways: keep the reading a source gives
			if other := mark(n.reading(*n.Other), values); rank(other.Status) > rank(marks[i].Status) {
				other.Other = &Reading{n.Value, n.Decimals, n.DecimalComma}
				marks[i] = other
			}
			marks[i].Ambiguous = true
		}
		if m := marks[i].Match; marks[i].Status != NotFound && m != nil {
			quoted[[2]string{m.Source, m.Path}] = true
		}
	}
	for i := range marks {
		if marks[i].Status != NotFound {
			continue
		}
		tries := []Number{marks[i].Number}
		if o := marks[i].Other; o != nil {
			tries = append(tries, marks[i].Number.reading(*o))
		}
		for _, n := range tries {
			if d := derive(n, values, quoted); d != nil {
				ambiguous := marks[i].Ambiguous
				marks[i] = Mark{Number: n, Status: Derived, Match: d, Ambiguous: ambiguous}
				break
			}
		}
	}
	return marks
}

// settle reads each number like "1,234" one way when the decimal mark is known: from d, or else
// from the numbers that show it beyond doubt, when they agree. Numbers it can't settle keep Other.
func settle(ns []Number, d Decimal) []Number {
	if d == DecimalAuto {
		points, commas := 0, 0
		for _, n := range ns {
			switch n.style {
			case '.':
				points++
			case ',':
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
		case n.Other == nil:
		case d == DecimalPoint:
			ns[i].Other = nil
		case d == DecimalComma:
			ns[i] = n.reading(*n.Other)
		}
	}
	return ns
}

type reading struct {
	as    float64
	how   string
	typed bool // the source says what the value is, and it is what the answer writes
}

func mark(n Number, values []Value) Mark {
	best := Mark{Number: n, Status: NotFound}
	var bestR reading
	bestGap := math.Inf(1)
	for _, v := range values {
		if n.Kind == Date {
			if v.Kind == Date && v.Text == n.Text {
				return Mark{Number: n, Status: Found, Match: &Match{Value: v}}
			}
			continue
		}
		for _, r := range readings(n, v) {
			st, gap := compare(n, r.as)
			if best.Match == nil || better(st, r, gap, best.Status, bestR, bestGap) {
				best = Mark{Number: n, Status: st, Match: &Match{Value: v, As: r.as, How: r.how}}
				bestR, bestGap = r, gap
			}
		}
	}
	return best
}

// better orders readings: a better status, then a value the source says is of the answer's kind,
// then the closer one, then one with no conversion.
func better(st Status, r reading, gap float64, bst Status, br reading, bgap float64) bool {
	if rank(st) != rank(bst) {
		return rank(st) > rank(bst)
	}
	if r.typed != br.typed {
		return r.typed
	}
	if math.Abs(gap-bgap) > 1e-12 {
		return gap < bgap
	}
	return r.how == "" && br.how != ""
}

var energyScale = map[[2]string]float64{
	{"Wh", "kWh"}: 1.0 / 1000, {"kWh", "Wh"}: 1000, {"W", "kW"}: 1.0 / 1000, {"kW", "W"}: 1000,
}

// readings are the ways a source value may appear in the answer, given how each is written.
// A value whose source says what it is (pence, a share, watt-hours) is read only as that; a value
// nothing describes may be read in any of the usual ways.
func readings(n Number, v Value) []reading {
	known := !(v.Kind == Plain && v.Unit == "")
	direct := []reading{{v.Value, "", known}}
	switch {
	case v.Kind == Date:
		return nil
	case !known:
		switch n.Kind {
		case Percent:
			if math.Abs(v.Value) <= 1 {
				return append(direct, reading{v.Value * 100, "as a percentage", false})
			}
		case Money:
			if n.Unit == "p" {
				return append(direct, reading{v.Value * 100, "pounds as pence", false})
			}
			return append(direct, reading{v.Value / 100, "pence as pounds", false})
		case Plain:
			switch n.Unit {
			case "kWh", "kW":
				return append(direct, reading{v.Value / 1000, "Wh as kWh", false})
			case "Wh", "W":
				return append(direct, reading{v.Value * 1000, "kWh as Wh", false})
			}
		}
		return direct
	}

	switch n.Kind {
	case Percent:
		switch v.Kind {
		case Percent:
			return direct
		case Share:
			return []reading{{v.Value * 100, "as a percentage", true}}
		}
	case Money:
		switch {
		case v.Kind != Money:
		case v.Unit == n.Unit:
			return direct
		case v.Unit == "p":
			return []reading{{v.Value / 100, "pence as pounds", true}}
		case n.Unit == "p":
			return []reading{{v.Value * 100, "pounds as pence", true}}
		}
	case Time:
		if v.Kind == Time {
			return direct
		}
	case Plain:
		switch {
		case n.Unit == "" && v.Kind == Plain:
			return []reading{{v.Value, "", false}} // a bare number says nothing about its unit
		case n.Unit == "":
		case v.Unit == n.Unit:
			return direct
		case energyScale[[2]string{v.Unit, n.Unit}] != 0:
			return []reading{{v.Value * energyScale[[2]string{v.Unit, n.Unit}], v.Unit + " as " + n.Unit, true}}
		}
	}
	return nil
}

// compare says whether as, rounded to the answer's decimals, gives the answer's number, and how far
// apart they are as a share of as.
func compare(n Number, as float64) (Status, float64) {
	gap := math.Abs(n.Value - as)
	if as != 0 {
		gap /= math.Abs(as)
	} else if n.Value != 0 {
		gap = math.Inf(1)
	}
	scale := math.Pow(10, float64(n.Decimals))
	if n.Kind == Time {
		scale = 60 // "16:00" shows minutes
	}
	if math.Abs(math.Round(as*scale)-n.Value*scale) < 1e-6 {
		return Found, gap
	}
	tol := Tolerance
	if n.Approx {
		tol = ApproxTolerance
	}
	if gap <= tol {
		return Near, gap
	}
	return NotFound, gap
}

func rank(s Status) int {
	switch s {
	case Found:
		return 2
	case Near:
		return 1
	}
	return 0
}

// Explain says in words what was found: `42% near 41.27% (timing: shares.before, 0.4127 as a percentage)`.
func (m Mark) Explain() string {
	text := strings.TrimSpace(m.Text)
	if m.Match == nil {
		return text + " not found"
	}
	where := m.Match.Source
	if m.Match.Path != "" {
		where += ": " + m.Match.Path
	}
	if m.Ambiguous {
		where = "read as " + strconv.FormatFloat(m.Value, 'f', -1, 64) + "; " + where
	}
	if m.Status == Derived {
		with := m.Match.With.Path
		if m.Match.With.Source != m.Match.Source {
			with = m.Match.With.Source + ": " + with
		}
		return fmt.Sprintf("%s derived: %s = %s (%s %s %s)", text, m.Match.How, format(m.Number, m.Match.As), where, m.Match.Op, with)
	}
	if m.Match.How != "" {
		orig := m.Match.Text
		if orig == "" {
			orig = format(Number{Kind: Plain, Decimals: 2}, m.Match.Value.Value)
		}
		where += ", " + orig + " " + m.Match.How
	}
	shown := m.Match.Text
	if m.Kind != Date {
		shown = format(m.Number, m.Match.As)
	}
	switch m.Status {
	case Found:
		return fmt.Sprintf("%s found (%s)", text, where)
	case Near:
		return fmt.Sprintf("%s near %s (%s)", text, shown, where)
	}
	return fmt.Sprintf("%s not found; closest %s (%s)", text, shown, where)
}

// format writes v the way n is written, with two more decimals than n shows (at most 4).
func format(n Number, v float64) string {
	if n.Kind == Time {
		h := math.Floor(v)
		return fmt.Sprintf("%02d:%02d", int(h), int(math.Round((v-h)*60)))
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if d := min(n.Decimals+2, 4); strings.Contains(s, ".") && len(s)-strings.Index(s, ".")-1 > d {
		s = strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v, 'f', d, 64), "0"), ".")
	}
	if n.DecimalComma {
		s = strings.Replace(s, ".", ",", 1)
	}
	switch {
	case n.Kind == Percent:
		return s + "%"
	case n.Kind == Money && n.Unit == "p":
		return s + "p"
	case n.Kind == Money && unitAfter(n):
		return s + " " + n.Unit
	case n.Kind == Money:
		return n.Unit + s
	case n.Unit != "":
		return s + " " + n.Unit
	}
	return s
}

// unitAfter reports whether a number's currency follows it, as in "12,50 €".
func unitAfter(n Number) bool {
	t := strings.TrimSpace(n.Text)
	r, _ := utf8.DecodeRuneInString(t)
	return t != "" && unicode.IsDigit(r)
}
