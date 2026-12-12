package numcheck

// Step 8: check the sums the answer writes out.
//
// An answer often shows its working: "$1,625 - $1,327 = $298", "($464 + $202) × 3 = $1,998", or
// the result first with its working in brackets, "$314 ($137 + $177)". Step 6 searches the tool
// result for values that give a number; here nothing is searched for. The working is done with the
// numbers as the answer writes them, and the result either agrees or it doesn't:
//   - it agrees, and every number in the working traces to the tool result (found, weak or
//     derived, by step 6 or by an earlier sum here): the result is Derived, worked out in the
//     answer. A sum can build on an earlier one, so "$1,625 - $1,327 = $298" traces when $1,327
//     does. It is as sure as its least sure number (confidence.go).
//   - it disagrees: the result is Miscalculated, whatever else gives it. "$1,625 - $1,327 = $289"
//     is wrong even with $289 somewhere in the tool result.
//
// Only plain numbers and money count, in working that is nothing but numbers, + − × ÷ and
// brackets, with up to two words after a number ("× 3 passengers"). A percentage, date, time or
// identifier, a hedged number ("about $300"), or anything else in the working, and the sum is left
// alone: a sum read wrongly would blame the model for a mistake it didn't make.

import (
	"math"
	"regexp"
	"sort"
	"strings"
)

// Equation is a sum the answer writes out, recorded on the mark of its result.
type Equation struct {
	Working  string  `json:"working"`  // the working as written, without the result or Markdown emphasis: "$1,625 - $1,327"
	Start    int     `json:"start"`    // byte offsets of the working in the answer, as written
	End      int     `json:"end"`      //
	Operands []int   `json:"operands"` // the marks the working uses, by index into Check's result
	Gives    float64 `json:"gives"`    // what the working comes to, in the result's terms
	Holds    bool    `json:"holds"`    // the result agrees with Gives, rounded the way the answer rounds
}

var (
	// operatorGapRe matches what may stand between two numbers of a working: up to two words after
	// the first number, closing brackets, one operator, opening brackets. A hyphen or en dash is a
	// minus only with space on both sides: "5-7 business days" is a range.
	operatorGapRe = regexp.MustCompile(`^((?:[ \t]*\pL+){0,2})[ \t*]*((?:\)[ \t*]*)*)([+−×x*/÷]|[ \t][-–][ \t])[ \t*]*((?:\([ \t*]*)*)$`)
	// equalsGapRe matches what may stand between the last number of a working and its result.
	equalsGapRe = regexp.MustCompile(`^((?:[ \t]*\pL+){0,2})[ \t*]*((?:\)[ \t*]*)*)[=＝][ \t*]*$`)
	// openGapRe matches the brackets that may open a working: "(" in "($464 + $202) × 3".
	openGapRe = regexp.MustCompile(`((?:\([ \t*]*)*)$`)
	// bracketOpenRe and bracketCloseRe match a result followed by its working in brackets.
	bracketOpenRe  = regexp.MustCompile(`^[ \t]*\([ \t]*$`)
	bracketCloseRe = regexp.MustCompile(`^((?:[ \t]*\pL+){0,2})[ \t]*\)`)
)

// emphasis removes Markdown bold and italic marks from a working as it is reported.
var emphasis = strings.NewReplacer("**", "", "__", "")

// token is one piece of a working: a number (a mark's index) or an operator or bracket.
type token struct {
	mark int  // the operand's index in marks, or -1
	op   rune // '+', '-', '*', '/', '(' or ')'
}

// equations finds the sums written out in text, given its marks in order, and returns each with the
// index of its result.
func equations(text string, marks []Mark) []struct {
	result int
	eq     Equation
	tokens []token
} {
	type found = struct {
		result int
		eq     Equation
		tokens []token
	}
	var out []found
	// "a op b = c": from each "=", read the working back from the number before it.
	for r := 1; r < len(marks); r++ {
		gap := text[marks[r-1].End:marks[r].Start]
		m := equalsGapRe.FindStringSubmatch(gap)
		if m == nil {
			continue
		}
		if r+1 < len(marks) && operatorGapRe.MatchString(text[marks[r].End:marks[r+1].Start]) {
			continue // "… = $725 - $503 = $222": $725 starts more working, it is no result
		}
		toks := closes(m[2])
		first := r - 1
		toks = append([]token{{mark: first}}, toks...)
		for first > 0 {
			g := operatorGapRe.FindStringSubmatch(text[marks[first-1].End:marks[first].Start])
			if g == nil {
				break
			}
			pre := append(closes(g[2]), token{mark: -1, op: operator(g[3])})
			pre = append(pre, opens(g[4])...)
			toks = append(append([]token{{mark: first - 1}}, pre...), toks...)
			first--
		}
		if first == r-1 {
			continue // one number is not a working
		}
		before, _ := tail(text, marks[first].Start)
		lead, ok := leadBrackets(openGapRe.FindStringSubmatch(before)[1], toks)
		if !ok {
			continue
		}
		toks = append(opens(lead), toks...)
		start := marks[first].Start - len(lead)
		working := strings.TrimRight(text[start:marks[r-1].End+strings.IndexAny(gap, "=＝")], " \t*")
		out = append(out, found{r, Equation{Working: working, Start: start, End: start + len(working)}, toks})
	}
	// "c (a op b)": a number, then its working in brackets.
	for r := 0; r+2 < len(marks); r++ {
		if !bracketOpenRe.MatchString(text[marks[r].End:marks[r+1].Start]) {
			continue
		}
		toks := []token{{mark: r + 1}}
		last := r + 1
		for last+1 < len(marks) {
			g := operatorGapRe.FindStringSubmatch(text[marks[last].End:marks[last+1].Start])
			if g == nil || g[2] != "" || g[4] != "" {
				break // brackets inside the brackets: left alone
			}
			toks = append(toks, token{mark: -1, op: operator(g[3])}, token{mark: last + 1})
			last++
		}
		end := bracketCloseRe.FindStringSubmatchIndex(text[marks[last].End:])
		if last == r+1 || end == nil {
			continue
		}
		start := marks[r+1].Start
		working := strings.TrimSpace(text[start : marks[last].End+end[3]])
		out = append(out, found{r, Equation{Working: working, Start: start, End: start + len(working)}, toks})
	}
	for i := range out {
		out[i].eq.Working = emphasis.Replace(out[i].eq.Working) // "**$1,625** − **$198**"
		for _, t := range out[i].tokens {
			if t.mark >= 0 {
				out[i].eq.Operands = append(out[i].eq.Operands, t.mark)
			}
		}
	}
	// Check them in the order they end, so a sum can use the result of one before it.
	sort.SliceStable(out, func(a, b int) bool { return out[a].eq.End < out[b].eq.End })
	return out
}

// operator gives the operator a written mark stands for.
func operator(s string) rune {
	switch strings.TrimSpace(s) {
	case "+":
		return '+'
	case "×", "x", "*":
		return '*'
	case "/", "÷":
		return '/'
	}
	return '-' // "-", "−", "–"
}

// opens and closes are the bracket tokens a gap holds.
func opens(s string) []token  { return brackets(s, '(') }
func closes(s string) []token { return brackets(s, ')') }

func brackets(s string, b rune) []token {
	var out []token
	for _, r := range s {
		if r == b {
			out = append(out, token{mark: -1, op: b})
		}
	}
	return out
}

// leadBrackets keeps of the brackets before a working's first number (lead) only those the working
// closes: in "Total ($100 + $50 = $150)" the bracket holds the sentence, not the working. ok is false
// when the working's brackets don't balance.
func leadBrackets(lead string, body []token) (string, bool) {
	depth, lowest := 0, 0
	for _, t := range body {
		switch t.op {
		case '(':
			depth++
		case ')':
			depth--
			lowest = min(lowest, depth)
		}
	}
	need := -lowest
	if depth+need != 0 || strings.Count(lead, "(") < need {
		return "", false
	}
	if need == 0 {
		return "", true
	}
	at := len(lead)
	for ; need > 0; need-- {
		at = strings.LastIndex(lead[:at], "(")
	}
	return lead[at:], true
}

// evaluate does the working, with × and ÷ before + and −, and each number in the result's terms
// ("33p" is £0.33 in a sum giving pounds). ok is false for anything it can't work.
func evaluate(toks []token, marks []Mark, result Number) (value float64, ok bool) {
	var nums []float64
	var ops []rune
	prec := func(op rune) int {
		if op == '*' || op == '/' {
			return 2
		}
		return 1
	}
	apply := func() bool {
		if len(nums) < 2 || len(ops) == 0 {
			return false
		}
		b, a, op := nums[len(nums)-1], nums[len(nums)-2], ops[len(ops)-1]
		nums, ops = nums[:len(nums)-2], ops[:len(ops)-1]
		switch op {
		case '+':
			a += b
		case '-':
			a -= b
		case '*':
			a *= b
		case '/':
			if b == 0 {
				return false
			}
			a /= b
		default:
			return false
		}
		nums = append(nums, a)
		return true
	}
	for _, t := range toks {
		switch {
		case t.mark >= 0:
			v, ok := operandValue(marks[t.mark].Number, result)
			if !ok {
				return 0, false
			}
			nums = append(nums, v)
		case t.op == '(':
			ops = append(ops, '(')
		case t.op == ')':
			for len(ops) > 0 && ops[len(ops)-1] != '(' {
				if !apply() {
					return 0, false
				}
			}
			if len(ops) == 0 {
				return 0, false
			}
			ops = ops[:len(ops)-1]
		default:
			for len(ops) > 0 && ops[len(ops)-1] != '(' && prec(ops[len(ops)-1]) >= prec(t.op) {
				if !apply() {
					return 0, false
				}
			}
			ops = append(ops, t.op)
		}
	}
	for len(ops) > 0 {
		if !apply() {
			return 0, false
		}
	}
	if len(nums) != 1 || math.IsNaN(nums[0]) || math.IsInf(nums[0], 0) {
		return 0, false
	}
	return nums[0], true
}

// operandValue is n's value in a sum whose result is result: pence become pounds in a sum giving
// pounds, and pounds pence in one giving pence. Only plain numbers and money count.
func operandValue(n Number, result Number) (float64, bool) {
	if !sumKind(n) {
		return 0, false
	}
	switch {
	case n.Kind == Money && n.Unit == "p" && result.Kind == Money && result.Unit != "p":
		return n.Value / 100, true
	case n.Kind == Money && n.Unit != "p" && result.Kind == Money && result.Unit == "p":
		return n.Value * 100, true
	}
	return n.Value, true
}

// sumKind reports whether n may take part in a written sum: a plain number or money, as a
// quantity, not hedged.
func sumKind(n Number) bool {
	return (n.Kind == Plain || n.Kind == Money) && n.Role == "" && !n.Approx
}

// checkEquations does step 8 on marks, whose confidence step 7 has given.
func checkEquations(text string, marks []Mark) []Mark {
	for _, f := range equations(text, marks) {
		res := &marks[f.result]
		if f.tokens == nil || !sumKind(res.Number) {
			continue
		}
		gives, ok := evaluate(f.tokens, marks, res.Number)
		if !ok {
			continue
		}
		if !sameMeasure(f.eq.Operands, marks, res.Number) {
			continue // "2 bags ($50 + $50)": the brackets break the 2 down, they don't work it out
		}
		eq := f.eq
		eq.Gives = gives
		st, _ := compare(res.Number, gives)
		eq.Holds = st == Found
		counts := countOperands(f.tokens, marks)
		switch {
		case !eq.Holds:
			*res = Mark{Number: res.Number, Status: Miscalculated, Match: res.Match, Ambiguous: res.Ambiguous, Equation: &eq}
		case res.Status == Found:
			res.Equation = &eq
		case traces(marks, eq.Operands, counts):
			*res = Mark{Number: res.Number, Status: Derived, Ambiguous: res.Ambiguous, Equation: &eq}
			*res = confideSum(*res, marks, counts)
		default:
			res.Equation = &eq // it adds up, but from a number that doesn't trace
		}
	}
	return marks
}

// sameMeasure reports whether a working and its result are both money or both not: a sum of money
// gives money, and money times a count is money.
func sameMeasure(idx []int, marks []Mark, result Number) bool {
	money := false
	for _, i := range idx {
		money = money || marks[i].Kind == Money
	}
	return money == (result.Kind == Money)
}

// countOperands are the numbers a working multiplies or divides by that may be counts the answer
// gives: whole numbers with no unit, next to × or ÷ ("$146 × 3 passengers"). They need not trace.
func countOperands(toks []token, marks []Mark) map[int]bool {
	counts := map[int]bool{}
	ops := make([]rune, 0, len(toks))
	for _, t := range toks {
		if t.op != '(' && t.op != ')' {
			ops = append(ops, t.op) // numbers (0) and operators, brackets left out
		}
	}
	for k, t := range toks {
		if t.mark < 0 {
			continue
		}
		n := marks[t.mark].Number
		if n.Kind != Plain || n.Unit != "" || n.Decimals != 0 || n.Value != math.Trunc(n.Value) || n.Value <= 0 {
			continue
		}
		at := 0 // where the number sits among ops
		for _, u := range toks[:k] {
			if u.op != '(' && u.op != ')' {
				at++
			}
		}
		if (at > 0 && (ops[at-1] == '*' || ops[at-1] == '/')) || (at+1 < len(ops) && ops[at+1] == '*') {
			counts[t.mark] = true
		}
	}
	return counts
}

// tracedBy is the mark that traces marks[i] to the tool result: marks[i] itself, or an earlier one
// with the same amount, which marks[i] repeats ("Total: $1,327 … $1,625 - $1,327"); -1 for none.
func tracedBy(marks []Mark, i int) int {
	traced := func(m Mark) bool { return m.Status == Found || m.Status == Weak || m.Status == Derived }
	if traced(marks[i]) {
		return i
	}
	n := marks[i].Number
	for j, m := range marks[:i] {
		if traced(m) && m.Kind == n.Kind && m.Unit == n.Unit && m.Value == n.Value {
			return j
		}
	}
	return -1
}

// traces reports whether every mark at idx traces to the tool result, counts aside.
func traces(marks []Mark, idx []int, counts map[int]bool) bool {
	for _, i := range idx {
		if counts[i] {
			continue
		}
		if tracedBy(marks, i) < 0 {
			return false
		}
	}
	return true
}
