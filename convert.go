package numcheck

import "math"

// Step 4a: the ways a source value may be written in the answer.
//
// A source may hold 0.41 where the answer says 41%, 47.3 (pence) where it says £0.47, or 1432 (Wh)
// where it says 1.43 kWh. candidates lists each way a value may appear, so step 4b can compare
// the answer's number with each.
//
// What a value may become depends on what its source says it is (source.go reads that from JSON
// key names):
//   - A value with a known kind or unit becomes only what fits: a share becomes a percentage,
//     pence become pounds, Wh become kWh. It never becomes something else, so 42.1 Wh can't
//     pass for 42%.
//   - A value with no known kind or unit may become any of the usual forms. Such matches rank
//     below matches with known units (see better in match.go).

// Conversion is how a source value was rewritten to compare it with the answer's number.
type Conversion string

const (
	NoConversion  Conversion = ""
	AsPercentage  Conversion = "as a percentage" // 0.41 → 41%
	PenceAsPounds Conversion = "pence as pounds" // 47.3 → £0.473
	PoundsAsPence Conversion = "pounds as pence" // 0.47 → 47p
	WhAsKWh       Conversion = "Wh as kWh"       // 1432 → 1.432 kWh
	KWhAsWh       Conversion = "kWh as Wh"
	WAsKW         Conversion = "W as kW"
	KWAsW         Conversion = "kW as W"
	AsIdentifier  Conversion = "as an identifier"            // "#1043" for an order_id of 1043 (match.go)
	AsIDNumber    Conversion = "the number in an identifier" // "#7359776" for gift_card_7359776 (match.go)
)

// fit is how well a value's kind suits the answer's number, for ranking matches (better, match.go).
type fit int

const (
	unitDropped fit = iota // the source gives a unit the answer leaves off: 3 kWh for "3 times"
	untyped                // the source doesn't say what the value is
	typed                  // the source says what the value is, and it is what the answer writes
)

// candidate is one way a source value may appear in the answer.
type candidate struct {
	as  float64    // the value in the answer's terms
	how Conversion // how it got there
	fit fit
}

// signed is a candidate that may have dropped the source value's minus sign.
type signed struct {
	candidate
	unsigned bool // a negative value written without its sign: "fell 5%" for -0.05
	brackets bool // a negative value written in brackets, as accounts do: "(£12)" for -12
}

// signedCandidates are the candidates for v, plus, when v is negative and the answer wrote n
// without a sign, each of them without the minus: an answer says "fell 5%" or "a loss of £3" where
// the source has -0.05 or -3. Money in brackets, "(£12)", is the way accounts write a negative, so
// its sign isn't left off. An answer that writes a sign must match it: "+5%" is not -5%.
func signedCandidates(n Number, v Value) []signed {
	var out []signed
	for _, c := range candidates(n, v) {
		out = append(out, signed{c, false, false})
		if !n.Signed && v.Value < 0 {
			c.as = -c.as
			out = append(out, signed{c, !n.Brackets, n.Brackets})
		}
	}
	return out
}

// mayBePence reports whether a value with no unit may be read as pence: a whole number of 100 or
// more. Small numbers, 5 or 50, fill policy text, and read as pence they match change by chance.
func mayBePence(x float64) bool {
	return x >= 100 && x == math.Trunc(x)
}

// guessedNear reports whether c only comes near through a guess: a value with no unit read as
// pence. Close to a guessed reading says nothing ("$100" against a card ending 9812), so such a
// candidate is used only when it matches, not even as the closest value.
func guessedNear(st Status, c signed) bool {
	return st == Near && c.fit == untyped && c.how == PenceAsPounds
}

// unitScales are the conversions between the energy and power units the answer may use.
var unitScales = map[[2]string]struct {
	factor float64
	how    Conversion
}{
	{"Wh", "kWh"}: {1.0 / 1000, WhAsKWh}, {"kWh", "Wh"}: {1000, KWhAsWh},
	{"W", "kW"}: {1.0 / 1000, WAsKW}, {"kW", "W"}: {1000, KWAsW},
}

// candidates lists the ways v may appear as the answer's number n. None means they can't be
// compared: a date, an identifier, or a value whose known unit doesn't fit (pence for a percentage).
func candidates(n Number, v Value) []candidate {
	if v.Kind == Date || v.Role == Identifier {
		return nil // dates and identifiers are compared as text, in mark
	}
	if !v.hasKnownUnit() {
		return untypedCandidates(n, v)
	}
	same := []candidate{{v.Value, NoConversion, typed}}
	switch n.Kind {
	case Percent:
		switch v.Kind {
		case Percent:
			return same
		case Share:
			return []candidate{{v.Value * 100, AsPercentage, typed}}
		}
	case Money:
		switch {
		case v.Kind != Money:
		case v.Unit == n.Unit || v.Unit == "": // "" is money in a currency the source doesn't name
			return same
		case v.Unit == "p":
			return []candidate{{v.Value / 100, PenceAsPounds, typed}}
		case n.Unit == "p":
			return []candidate{{v.Value * 100, PoundsAsPence, typed}}
		}
	case Time:
		if v.Kind == Time {
			return same
		}
	case Multiple:
		if v.Kind == Share || v.Kind == Multiple {
			return same // a ratio: "twice as much" against ratio 2.03; "3x" against "3x"
		}
	case Plain:
		switch {
		case v.Kind == Percent || v.Kind == Money || v.Kind == Time:
			return same // "33" may be 33p written without its unit
		case n.Unit == "" && v.Kind == Plain:
			return []candidate{{v.Value, NoConversion, unitDropped}} // "3" may be 3 kWh written without its unit
		case n.Unit == "":
			return nil // a share (0.41) is not written as a bare 0.41 in prose
		}
		if v.Unit == n.Unit {
			return same
		}
		if s, ok := unitScales[[2]string{v.Unit, n.Unit}]; ok {
			return []candidate{{v.Value * s.factor, s.how, typed}}
		}
	}
	return nil
}

// untypedCandidates: a value nothing describes may be the number as it is, or in the usual
// rewritings for the way the answer writes its number.
func untypedCandidates(n Number, v Value) []candidate {
	as := []candidate{{v.Value, NoConversion, untyped}}
	switch n.Kind {
	case Percent:
		if math.Abs(v.Value) <= 1 {
			as = append(as, candidate{v.Value * 100, AsPercentage, untyped})
		}
	case Money:
		if n.Unit == "p" {
			as = append(as, candidate{v.Value * 100, PoundsAsPence, untyped})
		} else if mayBePence(v.Value) {
			as = append(as, candidate{v.Value / 100, PenceAsPounds, untyped})
		}
	case Plain:
		switch n.Unit {
		case "kWh":
			as = append(as, candidate{v.Value / 1000, WhAsKWh, untyped})
		case "kW":
			as = append(as, candidate{v.Value / 1000, WAsKW, untyped})
		case "Wh":
			as = append(as, candidate{v.Value * 1000, KWhAsWh, untyped})
		case "W":
			as = append(as, candidate{v.Value * 1000, KWAsW, untyped})
		}
	}
	return as
}
