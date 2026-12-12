package numcheck

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Step 4b: compare an answer's number with every source value, and keep the best match.
//
// For each source value, each of its candidates (convert.go) is compared with the number:
//   - Found: the candidate, rounded to the decimals the answer shows, is the answer's number.
//     41.27 is found as "41%"; 41.6 is not (it rounds to 42).
//   - Near: not a rounding, but within Tolerance of the candidate (ApproxTolerance when the answer
//     hedges with "about", "roughly", ...).
//   - NotFound: neither. The closest candidate is kept, to say what the answer might have meant.
//
// When several values match, better decides which one the mark names.

// How far a number may be from a source value, as a share of the value, and still be Near.
const (
	Tolerance       = 0.05 // 5%
	ApproxTolerance = 0.10 // 10%, for a hedged number ("about 40%")
)

// How far a time of day may be from a source's and still be Near. A position has no size to take a
// share of, so this is a distance on the clock, measured either way round midnight.
const (
	TimeTolerance       = 15 * time.Minute
	ApproxTimeTolerance = 30 * time.Minute // for a hedged time ("around 4 p.m.")
)

// rank orders statuses for choosing between matches: a found match beats a near one.
func (s Status) rank() int {
	switch s {
	case Found:
		return 3
	case Derived:
		return 2
	case Near:
		return 1
	}
	return 0
}

// gap is how far apart two numbers are, as a share of the source's: 0.02 is 2% apart.
type gap float64

// mark compares n with every value and returns the best match found.
func mark(n Number, values []Value) Mark {
	if n.Kind == Date {
		return markDate(n, values)
	}
	if n.Role == Identifier {
		return markIdentifier(n, values)
	}
	best := Mark{Number: n, Status: NotFound}
	var bestC signed
	bestGap := gap(math.Inf(1))
	for _, v := range values {
		for _, c := range signedCandidates(n, v) {
			st, g := compare(n, c.as)
			if guessedNear(st, c) {
				continue
			}
			if best.Match == nil || better(st, c, g, best.Status, bestC, bestGap) {
				best = Mark{Number: n, Status: st, Match: &Match{Value: v, As: c.as, How: c.how, Unsigned: c.unsigned, Brackets: c.brackets}}
				bestC, bestGap = c, g
			}
		}
	}
	if best.Status != Found && mayName(n) {
		// "Order 1043": a bare whole number may be an identifier the source names.
		if v, st, how := nameMatch(idKey(n.Text), values, false); st == Found {
			return Mark{Number: n, Status: Found, Match: identifierMatch(v, how)}
		}
	}
	return best
}

// markIdentifier: an identifier is found only where a source names the same code (see idKey), and
// is near where a code differs by one character or two swapped ones: "A-1045" for "A-1043".
func markIdentifier(n Number, values []Value) Mark {
	v, st, how := nameMatch(idKey(n.Text), values, true)
	if st == NotFound {
		return Mark{Number: n, Status: NotFound}
	}
	return Mark{Number: n, Status: st, Match: identifierMatch(v, how)}
}

// mayName reports whether a bare number in the answer may also be an identifier: a whole number
// with at least MinIDDigits digits and nothing written around it ("Order 1043", not "3" or "1.5").
func mayName(n Number) bool {
	return isBareWhole(n) && digitCount(normalize(n.Text).text) >= MinIDDigits
}

// nameMatch finds the source value that names the code want, preferring an identifier, then an
// either value ("Room 101"), then, for a code that is all digits ("#1043"), a whole number nothing
// describes. Failing those, want may be the number of an identifier made of words and a number
// (codeNumber): "#7359776" for gift_card_7359776, found AsIDNumber. With near, a value one typo
// away is Near when nothing else names it.
func nameMatch(want string, values []Value, near bool) (Value, Status, Conversion) {
	var best, close, byNumber Value
	bestRank, haveClose, haveNumber := -1, false, false
	for _, v := range values {
		rank := -1
		switch {
		case v.Role == Identifier:
			rank = 2
		case v.Role == Either:
			rank = 1
		case !v.hasKnownUnit() && v.Value >= 0 && v.Value == math.Trunc(v.Value):
			rank = 0
		}
		if rank < 0 {
			continue
		}
		key := idKey(valueCode(v))
		if key == want && rank > bestRank {
			best, bestRank = v, rank
		}
		if rank == 2 && !haveNumber && codeNumber(valueCode(v)) == want {
			byNumber, haveNumber = v, true
		}
		if near && rank > 0 && !haveClose && oneTypo(key, want) {
			close, haveClose = v, true
		}
	}
	switch {
	case bestRank >= 0:
		return best, Found, AsIdentifier
	case haveNumber:
		return byNumber, Found, AsIDNumber
	case haveClose:
		return close, Near, AsIdentifier
	}
	return Value{}, NotFound, NoConversion
}

// wordCodeRe is a code made of words and then a number, as programs name records: lower-case
// words joined by underscores, gift_card_7359776, certificate_7504069. Codes written for people
// keep their letters as part of the code, and the number alone is not it: "SKU-20417", "A-1043",
// "#W5565470".
var wordCodeRe = regexp.MustCompile(`^[a-z]{2,}(?:_[a-z]{2,})*_([0-9]{3,})$`)

// codeNumber is the number of a code made of words and a number ("7359776" for gift_card_7359776),
// or "" for any other code.
func codeNumber(code string) string {
	if m := wordCodeRe.FindStringSubmatch(code); m != nil {
		return m[1]
	}
	return ""
}

// valueCode is a value written as a code: its text, or for a JSON number its digits.
func valueCode(v Value) string {
	if v.Text != "" {
		return v.Text
	}
	return strconv.FormatFloat(v.Value, 'f', -1, 64)
}

func identifierMatch(v Value, how Conversion) *Match {
	return &Match{Value: v, As: v.Value, How: how}
}

// oneTypo reports whether two codes of the same length, at least MinIDDigits long, differ in one
// character or in two neighbouring characters swapped.
func oneTypo(a, b string) bool {
	if len(a) != len(b) || len(a) < MinIDDigits || a == b {
		return false
	}
	first := -1
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			first = i
			break
		}
	}
	if a[first+1:] == b[first+1:] {
		return true // one character differs
	}
	return first+1 < len(a) && a[first] == b[first+1] && a[first+1] == b[first] && a[first+2:] == b[first+2:]
}

// markDate: a date is found only where a source has the same date: the same ISO 8601 form, however
// each is written (٢٠١٥-٠١-٠٧ is 2015-01-07).
func markDate(n Number, values []Value) Mark {
	for _, v := range values {
		if v.Kind == Date && sameDate(n.ISO, v.ISO) {
			return Mark{Number: n, Status: Found, Match: &Match{Value: v}}
		}
	}
	return Mark{Number: n, Status: NotFound}
}

// sameDate reports whether two ISO 8601 dates are the same day. A date without a year ("--01-07")
// is the same day as that date in any year.
func sameDate(a, b string) bool {
	switch {
	case strings.HasPrefix(a, "--") && len(b) == len("2015-01-07"):
		return a[1:] == b[4:]
	case strings.HasPrefix(b, "--") && len(a) == len("2015-01-07"):
		return b[1:] == a[4:]
	}
	return a == b
}

// compare says whether as, rounded to the answer's decimals, gives the answer's number; if not,
// whether it is near; and how far apart they are.
func compare(n Number, as float64) (Status, gap) {
	if n.Kind == Time {
		return compareTime(n, as)
	}
	g := math.Abs(n.Value - as)
	switch {
	case as != 0:
		g /= math.Abs(as)
	case n.Value != 0:
		g = math.Inf(1) // nothing is near zero as a share of zero
	}

	// step is the smallest change the answer's digits can show: 0.01 for "1.43", 1/60 for "16:00",
	// 1000 for "3.5만" (one decimal of ten thousand), 100000 for "1.5 million".
	step := math.Pow(10, -float64(n.Decimals))
	if n.Scale > 0 {
		step *= n.Scale
	}
	if math.Abs(math.Round(as/step)-n.Value/step) < 1e-6 {
		return Found, gap(g)
	}

	tol := Tolerance
	if n.Approx {
		tol = ApproxTolerance
	}
	if g <= tol {
		return Near, gap(g)
	}
	return NotFound, gap(g)
}

// compareTime compares a time of day with as, an hour of the day (14.5 is 14:30): found when as,
// rounded to the minute (to the second when the answer shows seconds), is the answer's time; near
// within TimeTolerance. The gap is the distance on the clock as a share of a day.
func compareTime(n Number, as float64) (Status, gap) {
	step := 1.0 / 60
	if len(n.ISO) == len("14:30:15") {
		step = 1.0 / 3600
	}
	g := clockDistance(n.Value, as)
	if clockDistance(n.Value, math.Round(as/step)*step) < 1e-6 {
		return Found, gap(g / 24)
	}
	tol := TimeTolerance
	if n.Approx {
		tol = ApproxTimeTolerance
	}
	if g <= tol.Hours()+1e-9 {
		return Near, gap(g / 24)
	}
	return NotFound, gap(g / 24)
}

// clockDistance is how many hours apart two hours of the day are, either way round midnight:
// 23:50 and 00:05 are a quarter of an hour apart.
func clockDistance(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 24)
	return math.Min(d, 24-d)
}

// better says whether a new match beats the best so far. In order:
//  1. the better status (found beats near beats not found);
//  2. the better fit: a value whose source says what it is, then one nothing describes, then
//     one whose unit the answer leaves off (convert.go);
//  3. a value whose sign the answer keeps beats one it drops ("fell 5%" for -0.05, convert.go);
//  4. the closer value;
//  5. a value compared as it is beats one that needed a Conversion.
func better(st Status, c signed, g gap, bestSt Status, bestC signed, bestGap gap) bool {
	if st.rank() != bestSt.rank() {
		return st.rank() > bestSt.rank()
	}
	if c.fit != bestC.fit {
		return c.fit > bestC.fit
	}
	if c.unsigned != bestC.unsigned {
		return !c.unsigned
	}
	if math.Abs(float64(g-bestGap)) > 1e-12 {
		return g < bestGap
	}
	return c.how == NoConversion && bestC.how != NoConversion
}
