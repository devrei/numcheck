package numcheck

// Step 5: mark found numbers that prove little.
//
// A tool result with a few dozen values almost always holds a 3 somewhere: a count, an hour, an
// index. So "It ran 3 times" is found whether or not the 3 came from the tool. A found number is
// marked Weak when both:
//   - it is bare: no unit, currency, percent sign or time of day, so it could match anything; and
//   - it is a single digit (0-9, no decimals), or at least WeakPlaces different source values give it,
//     so there is no telling which one, if any, the answer meant.
//
// A weak number still traces to the tool; it just isn't evidence. Weak numbers don't count as
// quoted values for step 6, and a made-up-number rate should leave them out.

// WeakPlaces: a bare number that at least this many different source values give is weak.
const WeakPlaces = 3

// WeakReason says why a number was marked Weak.
type WeakReason string

const (
	SingleDigit   WeakReason = "a single digit"
	SeveralPlaces WeakReason = "given by several values"
)

// isBare reports whether n carries nothing that limits what it can match.
func isBare(n Number) bool {
	return n.Kind == Plain && n.Unit == "" && n.Role != Identifier
}

// weakReason says why a found number is weak, or "" when it isn't.
func weakReason(m Mark, places int) WeakReason {
	switch {
	case m.Status != Found || !isBare(m.Number):
		return ""
	case m.Decimals == 0 && m.Value >= 0 && m.Value <= 9:
		return SingleDigit
	case places >= WeakPlaces:
		return SeveralPlaces
	}
	return ""
}

// places counts the different source values that give n (status Found in compare).
func places(n Number, values []Value) int {
	count := 0
	for _, v := range values {
		for _, c := range signedCandidates(n, v) {
			if st, _ := compare(n, c.as); st == Found {
				count++
				break
			}
		}
	}
	return count
}

// markWeak marks m Weak when it proves little, recording why and in how many places it was found.
func markWeak(m Mark, values []Value) Mark {
	if m.Status != Found || !isBare(m.Number) {
		return m
	}
	m.Places = places(m.Number, values)
	if r := weakReason(m, m.Places); r != "" {
		m.Status, m.WeakBecause = Weak, r
	}
	return m
}
