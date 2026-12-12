package numcheck

// The result types, and CheckWith: the pipeline that runs the steps in doc.go in order.

// Status is what Check found for one number.
type Status string

const (
	Found    Status = "found"     // a source value gives it, once rounded the way the answer rounds it
	Weak     Status = "weak"      // found, but bare and easily matched, so it proves little (weak.go)
	Derived  Status = "derived"   // no source value gives it, but two of them do: 1.43 kWh × 33p
	Near     Status = "near"      // within Tolerance of a source value, but not a rounding of it
	NotFound Status = "not_found" // nothing close; Match, if any, is the closest value
)

// Mark is one number in the answer and what Check found for it.
type Mark struct {
	Number
	Status Status `json:"status"`
	Match  *Match `json:"match,omitempty"` // nil only when no source value could be compared at all
	// Ambiguous: the number could be read two ways ("1,234", 07/01/2015) and nothing in the answer said which.
	// Number holds the reading used, Other the one not used.
	Ambiguous bool `json:"ambiguous,omitempty"`

	// For a bare number found (Found or Weak): how many source values give it, and why it is weak.
	Places      int        `json:"places,omitempty"`
	WeakBecause WeakReason `json:"weak_because,omitempty"`

	// For a number that traces to the tool result (Found, Weak, Derived): how much that proves, and
	// why it isn't more (confidence.go).
	Confidence Confidence `json:"confidence,omitempty"`
	Doubts     []Doubt    `json:"doubts,omitempty"`
}

// Match is the source value a number was compared with.
type Match struct {
	Value
	As  float64    `json:"as"`            // the source value in the answer's terms: 0.4127 as 41.27 for "41%"
	How Conversion `json:"how,omitempty"` // how the source value was rewritten to compare, if at all
	// Unsigned: the source value is negative and the answer writes it without its sign ("fell 5%").
	Unsigned bool `json:"unsigned,omitempty"`
	// Brackets: the source value is negative and the answer writes it in brackets, as accounts do ("(£12)").
	Brackets bool `json:"brackets,omitempty"`

	// For a derived number only: Value is the first operand, With the second, and More any others
	// (a sum of several values the answer quotes, derive.go).
	Op      Op      `json:"op,omitempty"`
	With    *Value  `json:"with,omitempty"`
	More    []Value `json:"more,omitempty"`
	Working string  `json:"working,omitempty"` // "1.43 kWh × 33p", each value as its source has it
}

// Options change how Check reads an answer. The zero value is the default.
type Options struct {
	Decimal   Decimal   // the answer's decimal mark; DecimalAuto works it out (see decimal.go)
	DateOrder DateOrder // day or month first in dates like 07/01/2015; DatesAuto works it out (see dates.go)
}

// Check marks every number in answer against the numbers in sources, with default Options.
func Check(answer string, sources []Source) []Mark {
	return CheckWith(answer, sources, Options{})
}

// CheckWith marks every number in answer against the numbers in sources.
func CheckWith(answer string, sources []Source, opts Options) []Mark {
	// Step 1 and 2: the answer's numbers, with doubtful readings settled where the answer allows.
	numbers := settleDates(settle(Extract(answer), opts.Decimal), opts.DateOrder)

	// Step 3: every number in every source.
	var values []Value
	for _, s := range sources {
		values = append(values, s.Values()...)
	}

	// Step 4: compare each number with every value. A number still read two ways is marked
	// both ways, and the better mark is kept.
	marks := make([]Mark, len(numbers))
	for i, n := range numbers {
		marks[i] = markBothReadings(n, values)
	}

	// Step 5: found numbers that prove little become Weak.
	for i := range marks {
		marks[i] = markWeak(marks[i], values)
	}

	// Step 6: numbers not found may be worked out from two values, or be the sum of several the
	// answer quotes. Values the answer quotes elsewhere are preferred, so collect those first (weak
	// numbers don't count as quotes).
	quoted := quotedValues(marks)
	for i := range marks {
		if marks[i].Status == NotFound {
			marks[i] = deriveMark(marks[i], values, quoted)
		}
		if marks[i].Status == NotFound {
			if s := sumOfQuoted(marks[i].Number, marks, i); s != nil {
				marks[i] = Mark{Number: marks[i].Number, Status: Derived, Match: s, Ambiguous: marks[i].Ambiguous}
			}
		}
	}

	// Step 7: how much each mark proves.
	for i := range marks {
		marks[i] = confide(marks[i], values)
	}
	return marks
}

// markBothReadings marks n, and when n is still read two ways, keeps the reading that marks better.
func markBothReadings(n Number, values []Value) Mark {
	m := mark(n, values)
	if n.Other == nil {
		return m
	}
	other := mark(n.reading(*n.Other), values)
	if other.Status.rank() > m.Status.rank() {
		r := n.readingNow()
		other.Other = &r // the reading not used
		m = other
	}
	m.Ambiguous = true
	return m
}

// deriveMark tries to derive a not-found number, in each reading it may have.
func deriveMark(m Mark, values []Value, quoted map[ValueKey]bool) Mark {
	tries := []Number{m.Number}
	if m.Other != nil {
		tries = append(tries, m.Number.reading(*m.Other))
	}
	for _, n := range tries {
		if d := derive(n, values, quoted); d != nil {
			return Mark{Number: n, Status: Derived, Match: d, Ambiguous: m.Ambiguous}
		}
	}
	return m
}

// quotedValues are the source values the answer's found or near numbers came from.
func quotedValues(marks []Mark) map[ValueKey]bool {
	quoted := map[ValueKey]bool{}
	for _, m := range marks {
		if (m.Status == Found || m.Status == Near) && m.Match != nil {
			quoted[m.Match.Key()] = true
		}
	}
	return quoted
}
