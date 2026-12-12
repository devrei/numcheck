package numcheck

import (
	"math"
	"strings"
)

// A number that no source value gives may still come from two of them: 1.43 kWh × 33p = £0.47.
// derive looks for that, but only among values whose source says what they are (pence, kWh, a
// share), only in combinations whose units make sense together, and only when the result rounds
// exactly to the answer's number. Any looser and two of a few hundred values would match almost
// anything by chance.

// dim is what a quantity measures, and factor turns it into that measure's base unit.
type dim struct {
	what   string // "money£", "money$", "money€", "energy", "power", "share"
	factor float64
}

// dimOf says what an answer's number measures; ok is false for bare numbers, times and dates.
func dimOfNumber(n Number) (dim, bool) {
	switch n.Kind {
	case Money:
		return moneyDim(n.Unit)
	case Percent:
		return dim{"share", 0.01}, true
	case Plain:
		return unitDim(n.Unit)
	}
	return dim{}, false
}

func dimOfValue(v Value) (dim, bool) {
	switch v.Kind {
	case Money:
		return moneyDim(v.Unit)
	case Percent:
		return dim{"share", 0.01}, true
	case Share:
		return dim{"share", 1}, true
	case Plain:
		return unitDim(v.Unit)
	}
	return dim{}, false
}

func moneyDim(unit string) (dim, bool) {
	switch unit {
	case "p":
		return dim{"money£", 0.01}, true
	case "£", "$", "€":
		return dim{"money" + unit, 1}, true
	}
	return dim{}, false
}

func unitDim(unit string) (dim, bool) {
	switch unit {
	case "Wh":
		return dim{"energy", 1}, true
	case "kWh":
		return dim{"energy", 1000}, true
	case "W":
		return dim{"power", 1}, true
	case "kW":
		return dim{"power", 1000}, true
	}
	return dim{}, false
}

type operand struct {
	v    Value
	d    dim
	base float64 // the value in its measure's base unit
}

// derive finds two source values that give n, or nil. When several pairs do, it takes the one
// using more values the answer quotes elsewhere (a model working something out tends to use the
// figures it has just given), then the closer one.
func derive(n Number, values []Value, quoted map[[2]string]bool) *Match {
	want, ok := dimOfNumber(n)
	if !ok {
		return nil
	}
	var ops []operand
	for _, v := range values {
		if d, ok := dimOfValue(v); ok {
			ops = append(ops, operand{v, d, v.Value * d.factor})
		}
	}

	var best *Match
	bestGap, bestQuoted := math.Inf(1), -1
	try := func(a, b operand, op string, result float64, d dim) {
		if d.what != want.what || math.IsNaN(result) || math.IsInf(result, 0) {
			return
		}
		as := result / want.factor
		st, gap := compare(n, as)
		if st != Found {
			return
		}
		q := 0
		for _, v := range []Value{a.v, b.v} {
			if quoted[[2]string{v.Source, v.Path}] {
				q++
			}
		}
		if q > bestQuoted || (q == bestQuoted && gap < bestGap-1e-12) {
			bv := b.v
			best = &Match{Value: a.v, With: &bv, Op: op, As: as, How: show(a.v) + " " + op + " " + show(b.v)}
			bestGap, bestQuoted = gap, q
		}
	}
	for i, a := range ops {
		for j, b := range ops {
			if i == j {
				continue
			}
			switch {
			// Energy at a price per kWh: the price is in money a kWh, the energy in Wh.
			case a.d.what == "energy" && strings.HasPrefix(b.d.what, "money"):
				try(a, b, "×", a.base/1000*b.base, b.d)
			// A share of something is that thing.
			case a.d.what == "share" && b.d.what != "share":
				try(a, b, "×", a.base*b.base, b.d)
			}
			if a.d.what == b.d.what {
				if i < j {
					try(a, b, "+", a.base+b.base, a.d)
				}
				try(a, b, "−", a.base-b.base, a.d)
				if b.base != 0 {
					try(a, b, "÷", a.base/b.base, dim{"share", 1})
				}
			}
		}
	}
	return best
}

// show writes a source value with its unit: "33p", "1.43 kWh", "0.41".
func show(v Value) string {
	if v.Text != "" {
		return v.Text
	}
	if v.Kind == Share {
		return format(Number{Kind: Plain, Decimals: 2}, v.Value)
	}
	return format(Number{Kind: v.Kind, Unit: v.Unit, Decimals: 2}, v.Value)
}
