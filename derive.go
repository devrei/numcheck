package numcheck

import (
	"math"
	"strings"
)

// Step 6: look for numbers worked out from two source values.
//
// A number no source value gives may still come from two of them: 1.43 kWh × 33p = £0.47.
// Two of a few hundred values combine into almost anything, so derive is strict:
//   - only values whose source says what they are (pence, kWh, a share, a "price") take part;
//   - only these combinations, whose units fit together:
//     energy × price          → money   (1.43 kWh × 33p a kWh = 47.19p)
//     share × anything        → that thing (0.25 × £120 = £30)
//     a + b, a − b            → the same measure (1 kWh + 1.5 kWh)
//     a ÷ b, of one measure   → a share (1 kWh ÷ 1.5 kWh = 67%)
//   - the result must round exactly to the answer's number (Found in compare), not just be near.
//
// When several pairs fit, the pair using more values the answer quotes elsewhere wins (a model
// working something out tends to use figures it has just given), then the closer one.

// Op is how two values were combined.
type Op string

const (
	Times  Op = "×"
	Divide Op = "÷"
	Plus   Op = "+"
	Minus  Op = "−"
)

// Measure is what a quantity measures. Amounts of one measure can be added and compared.
type Measure string

const (
	Energy Measure = "energy"
	Power  Measure = "power"
	Ratio  Measure = "share" // shares and percentages
)

// moneyIn is the measure of amounts in one currency: pounds and pence are one measure.
func moneyIn(currency string) Measure { return Measure("money " + currency) }

func (m Measure) isMoney() bool { return len(m) > 6 && m[:6] == "money " }

// quantity is a measure and the factor that turns a value into the measure's base unit
// (pounds, Wh, W, or a 0-1 share): 33p is 0.33 pounds, 1.43 kWh is 1430 Wh, 41% is 0.41.
type quantity struct {
	measure Measure
	factor  float64
}

// quantityOf says what an answer's number measures. ok is false for bare numbers, times and
// dates, which are never derived.
func quantityOf(n Number) (q quantity, ok bool) {
	switch n.Kind {
	case Money:
		return moneyQuantity(n.Unit)
	case Percent:
		return quantity{Ratio, 0.01}, true
	case Multiple:
		return quantity{Ratio, 1}, true // "twice as much": one value ÷ another = 2
	case Plain:
		return unitQuantity(n.Unit)
	}
	return quantity{}, false
}

// valueQuantity says what a source value measures. ok is false when its source doesn't say.
func valueQuantity(v Value) (q quantity, ok bool) {
	switch v.Kind {
	case Money:
		return moneyQuantity(v.Unit)
	case Percent:
		return quantity{Ratio, 0.01}, true
	case Share:
		return quantity{Ratio, 1}, true
	case Plain:
		return unitQuantity(v.Unit)
	}
	return quantity{}, false
}

func moneyQuantity(unit string) (quantity, bool) {
	switch unit {
	case "":
		return quantity{moneyIn(""), 1}, true // a source's "price" that names no currency (source.go)
	case "p":
		return quantity{moneyIn("£"), 0.01}, true
	}
	return quantity{moneyIn(unit), 1}, true
}

func unitQuantity(unit string) (quantity, bool) {
	switch unit {
	case "Wh":
		return quantity{Energy, 1}, true
	case "kWh":
		return quantity{Energy, 1000}, true
	case "W":
		return quantity{Power, 1}, true
	case "kW":
		return quantity{Power, 1000}, true
	}
	return quantity{}, false
}

// operand is a source value that may take part, in its measure's base unit.
type operand struct {
	v    Value
	q    quantity
	base float64
}

// derive finds the pair of source values that gives n, or nil.
func derive(n Number, values []Value, quoted map[ValueKey]bool) *Match {
	want, ok := quantityOf(n)
	if !ok {
		return nil
	}
	var ops []operand
	for _, v := range values {
		if q, ok := valueQuantity(v); ok {
			if q.measure == moneyIn("") && want.measure.isMoney() {
				q.measure = want.measure // money in no named currency is taken to be the answer's
			}
			ops = append(ops, operand{v, q, v.Value * q.factor})
		}
	}

	var best *Match
	bestGap, bestQuoted := gap(math.Inf(1)), -1
	// try keeps a result that gives n, if it beats the best so far.
	try := func(a, b operand, op Op, result float64, measure Measure) {
		if measure != want.measure || math.IsNaN(result) || math.IsInf(result, 0) {
			return
		}
		as := result / want.factor
		st, g := compare(n, as)
		if st != Found {
			return
		}
		q := 0
		for _, v := range []Value{a.v, b.v} {
			if quoted[v.Key()] {
				q++
			}
		}
		if q > bestQuoted || (q == bestQuoted && g < bestGap-1e-12) {
			bv := b.v
			best = &Match{Value: a.v, With: &bv, Op: op, As: as, Working: a.v.SourceText() + " " + string(op) + " " + b.v.SourceText()}
			bestGap, bestQuoted = g, q
		}
	}

	for i, a := range ops {
		for j, b := range ops {
			if i == j {
				continue
			}
			switch {
			case a.q.measure == Energy && b.q.measure.isMoney():
				// Energy at a price a kWh: base energy is Wh, so divide by 1000.
				try(a, b, Times, a.base/1000*b.base, b.q.measure)
			case a.q.measure == Ratio && b.q.measure != Ratio:
				// A share of something is that thing.
				try(a, b, Times, a.base*b.base, b.q.measure)
			}
			if a.q.measure == b.q.measure {
				if i < j { // a + b and b + a are the same
					try(a, b, Plus, a.base+b.base, a.q.measure)
				}
				try(a, b, Minus, a.base-b.base, a.q.measure)
				if b.base != 0 {
					try(a, b, Divide, a.base/b.base, Ratio)
				}
			}
		}
	}
	return best
}

// sumOfQuoted finds a run of three or more numbers the answer quotes, one after another, that add
// up to n, the answer's number at marks[self]: "$186.06, $202.13 and $339.85: $728.04 in all".
// Two values come from any in the source (derive), but a total of more comes only from numbers
// the answer itself lists, in the order it lists them: so many values sum to almost anything.
// Only found numbers of n's measure count, read as their source values.
func sumOfQuoted(n Number, marks []Mark, self int) *Match {
	want, ok := quantityOf(n)
	if !ok {
		return nil
	}
	var items []operand
	for j, m := range marks {
		if j == self || m.Status != Found || m.Match == nil || m.Match.Unsigned || m.Match.Brackets {
			continue
		}
		q, ok := valueQuantity(m.Match.Value)
		if ok && q.measure == moneyIn("") && want.measure.isMoney() {
			q.measure = want.measure // money in no named currency is taken to be the answer's
		}
		if ok && q.measure == want.measure {
			items = append(items, operand{m.Match.Value, q, m.Match.Value.Value * q.factor})
		}
	}
	for a := range items {
		sum := 0.0
		for b := a; b < len(items); b++ {
			sum += items[b].base
			if b-a < 2 {
				continue
			}
			as := sum / want.factor
			if st, _ := compare(n, as); st == Found {
				run := items[a : b+1]
				working := make([]string, len(run))
				more := make([]Value, 0, len(run)-2)
				for k, it := range run {
					working[k] = it.v.SourceText()
					if k >= 2 {
						more = append(more, it.v)
					}
				}
				with := run[1].v
				return &Match{Value: run[0].v, With: &with, More: more, Op: Plus, As: as, Working: strings.Join(working, " + ")}
			}
		}
	}
	return nil
}
