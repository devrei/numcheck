package numcheck

// Step 7: say how sure each mark is.
//
// A status says what was found; Confidence says how much that proves. "£42.50" found in a
// "total_gbp" field could hardly be chance. "12" found among sixty untyped numbers could well be.
// So each number that traces to the tool result (Found, Weak, Derived) gets a Confidence, with the
// Doubts that lowered it. Near and NotFound numbers trace to nothing, and get none.
//
// Each doubt is medium or low (see Doubt.level), and the worst one decides: no doubts is High, any
// low doubt Low, otherwise Medium. Doubts don't add up: two often share a cause (a source that
// doesn't say 0.32 is a share is both why it was converted untyped and why so few digits count).

import "math"

// Confidence is how much a mark proves that its number came from the tool result.
type Confidence string

const (
	High   Confidence = "high"
	Medium Confidence = "medium"
	Low    Confidence = "low"
)

// Doubt is a reason a mark's Confidence is not High.
type Doubt string

const (
	// Weak numbers (weak.go) carry their WeakReason as a low doubt.
	SingleDigitDoubt   Doubt = Doubt(SingleDigit)   // low
	SeveralPlacesDoubt Doubt = Doubt(SeveralPlaces) // low

	// Few digits, against a value nothing describes: one step of the last digit is over 2% of the
	// number ("42%"), or over 10% for VeryFewDigits ("12"), so a chance match is easy.
	FewDigits         Doubt = "few digits shown"
	VeryFewDigits     Doubt = "very few digits shown"                     // low
	UnitLeftOff       Doubt = "unit left off"                             // "3" for 3 kWh
	UntypedConversion Doubt = "converted though the source gives no unit" // 0.41 as 41%, nothing saying it is a share
	MoreThanOne       Doubt = "given by more than one value"
	SignLeftOff       Doubt = "sign left off"                          // "fell 5%" for -0.05
	ReadFromWords     Doubt = "read from words"                        // "a third"
	ReadTwoWays       Doubt = "read two ways"                          // "1,234", 07/01/2015
	NoYear            Doubt = "no year given"                          // "7 January" for 2015-01-07
	BareIdentifier    Doubt = "a bare number matched an identifier"    // "Order 1043" for order_id 1043
	IDNumberOnly      Doubt = "only the number of an identifier given" // "#7359776" for gift_card_7359776
	WorkedOut         Doubt = "worked out from two values"             // derived
	AddedUp           Doubt = "added up from values the answer lists"  // a sum of three or more
	TimesCount        Doubt = "times a count the answer gives"         // a written sum, "$146 × 3 passengers" (equation.go)
)

// level is how far a doubt lowers confidence: Medium or Low.
func (d Doubt) level() Confidence {
	switch d {
	case SingleDigitDoubt, SeveralPlacesDoubt, VeryFewDigits:
		return Low
	}
	return Medium
}

// How precise a number's digits are, as one step of its last digit over the number: "12" is
// 1/12, about 8%; "£42.50" 0.01/42.5, about 0.02%. Coarser than these, a match against a value
// nothing describes could be chance.
const (
	fewDigitsStep     = 0.02 // 2%: a doubt
	veryFewDigitsStep = 0.10 // 10%: a low doubt
)

// confide gives a mark its Confidence and Doubts. values are all the source values, for counting
// how many give the number.
func confide(m Mark, values []Value) Mark {
	if m.Status != Found && m.Status != Weak && m.Status != Derived {
		return m
	}
	m.Doubts = doubts(m, values)
	m.Confidence = High
	for _, d := range m.Doubts {
		if l := d.level(); l == Low || m.Confidence == High {
			m.Confidence = l
		}
	}
	return m
}

// confideSum gives a sum's result, worked out in the answer, the confidence of its least sure
// number, with all their doubts: the arithmetic is checked exactly, so it adds none of its own.
func confideSum(m Mark, marks []Mark, counts map[int]bool) Mark {
	rank := map[Confidence]int{Low: 0, Medium: 1, High: 2}
	m.Confidence = High
	seen := map[Doubt]bool{}
	add := func(d Doubt) {
		if !seen[d] {
			seen[d] = true
			m.Doubts = append(m.Doubts, d)
		}
	}
	for _, i := range m.Equation.Operands {
		if counts[i] {
			add(TimesCount)
			if m.Confidence == High {
				m.Confidence = Medium
			}
			continue
		}
		o := marks[tracedBy(marks, i)]
		if rank[o.Confidence] < rank[m.Confidence] {
			m.Confidence = o.Confidence
		}
		for _, d := range o.Doubts {
			add(d)
		}
	}
	if m.Ambiguous {
		add(ReadTwoWays)
		if l := ReadTwoWays.level(); l == Low || m.Confidence == High {
			m.Confidence = l
		}
	}
	return m
}

// doubts lists what makes m prove less than it seems, in a fixed order.
func doubts(m Mark, values []Value) []Doubt {
	var out []Doubt
	if m.Status == Weak {
		out = append(out, Doubt(m.WeakBecause))
	}
	switch {
	case m.Status == Derived:
		if len(m.Match.More) > 0 {
			out = append(out, AddedUp)
		} else {
			out = append(out, WorkedOut)
		}
	case m.Status == Found && m.Match != nil: // a weak number's reason already says it all
		out = append(out, matchDoubts(m, values)...)
	}
	if m.Match != nil && m.Match.Unsigned {
		out = append(out, SignLeftOff)
	}
	if m.Words {
		out = append(out, ReadFromWords)
	}
	if m.Ambiguous {
		out = append(out, ReadTwoWays)
	}
	return out
}

// matchDoubts are the doubts about a found number's match with a single value.
func matchDoubts(m Mark, values []Value) []Doubt {
	var out []Doubt
	switch {
	case m.Kind == Date:
		if len(m.ISO) > 2 && m.ISO[:2] == "--" {
			out = append(out, NoYear)
		}
		return out
	case m.Match.How == AsIdentifier || m.Match.How == AsIDNumber:
		if m.Match.How == AsIDNumber {
			out = append(out, IDNumberOnly)
		}
		if m.Role != Identifier {
			out = append(out, BareIdentifier)
		}
		return out
	case m.Kind == Time:
		return out // a time of day matches to the minute: chance is rare
	case m.Match.How == Counted:
		return out // a count the answer names: "2 passengers" for a list of two
	}

	c := fitOf(m.Number, m.Match.Value, m.Match.How)
	switch {
	case c == unitDropped:
		out = append(out, UnitLeftOff)
	case c == untyped && m.Match.How != NoConversion:
		out = append(out, UntypedConversion)
	}
	if c != typed {
		switch p := precision(m.Number); {
		case p > veryFewDigitsStep:
			out = append(out, VeryFewDigits)
		case p > fewDigitsStep:
			out = append(out, FewDigits)
		}
	}
	if places(m.Number, values) > 1 {
		out = append(out, MoreThanOne)
	}
	return out
}

// fitOf is how well v suits n when compared as how: the fit of that candidate (convert.go).
func fitOf(n Number, v Value, how Conversion) fit {
	for _, c := range candidates(n, v) {
		if c.how == how {
			return c.fit
		}
	}
	return untyped
}

// precision is one step of n's last digit as a share of n: 1/12 for "12", 0.01/42.5 for "£42.50".
func precision(n Number) float64 {
	if n.Value == 0 {
		return math.Inf(1)
	}
	step := math.Pow(10, -float64(n.Decimals))
	if n.Scale > 0 {
		step *= n.Scale
	}
	return step / math.Abs(n.Value)
}
