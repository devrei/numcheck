package numcheck

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Explain says in words what was found for a number, for example:
//
//	42% near 41.27% (timing: shares.before, 0.4127 as a percentage)
//	£0.47 derived: 1.43 kWh × 33p = £0.4719 (timing: per_use_kwh × price_p)
//	£412 not found; closest £0.47 (timing: cost_p, 47.3 pence as pounds)
//	3 weak: a single digit (timing: home)
func (m Mark) Explain() string {
	text := strings.TrimSpace(m.Text)
	switch {
	case m.Status == Miscalculated:
		return fmt.Sprintf("%s miscalculated: %s is %s", text, m.Equation.Working, m.Gives())
	case m.Status == Derived && m.Equation != nil:
		return fmt.Sprintf("%s derived: %s = %s (worked out in the answer)", text, m.Equation.Working, text)
	}
	if m.Match == nil {
		return text + " not found"
	}
	where := m.Match.Source
	if m.Match.Path != "" {
		where += ": " + m.Match.Path
	}
	if m.Ambiguous {
		read := strconv.FormatFloat(m.Value, 'f', -1, 64)
		if m.Kind == Date {
			read = m.ISO // 07/01/2015 read as 2015-01-07
		}
		where = "read as " + read + "; " + where
	}
	if m.Words {
		where = "read as " + format(Number{Kind: m.Kind}, m.Value) + "; " + where // "a third": 33%
	}
	if m.Status == Derived {
		for _, v := range append([]Value{*m.Match.With}, m.Match.More...) {
			with := v.Path
			if v.Source != m.Match.Source {
				with = v.Source + ": " + with
			}
			where += " " + string(m.Match.Op) + " " + with
		}
		return fmt.Sprintf("%s derived: %s = %s (%s)", text, m.Match.Working, m.Shown(), where)
	}
	if r := m.Match.Rewritten(); r != "" {
		where += ", " + r
	}
	switch m.Status {
	case Found:
		return fmt.Sprintf("%s found (%s)", text, where)
	case Weak:
		why := string(m.WeakBecause)
		if m.WeakBecause == SeveralPlaces {
			why = fmt.Sprintf("given by %d values", m.Places)
		}
		return fmt.Sprintf("%s weak: %s (%s)", text, why, where)
	case Near:
		return fmt.Sprintf("%s near %s (%s)", text, m.Shown(), where)
	}
	return fmt.Sprintf("%s not found; closest %s (%s)", text, m.Shown(), where)
}

// Gives is what the sum the answer writes out for m comes to, written as the answer writes m:
// "$1,427" for "$1,625 - $198 = $1,472". Empty without an Equation.
func (m Mark) Gives() string {
	if m.Equation == nil {
		return ""
	}
	return groupedLike(m.Number, format(m.Number, m.Equation.Gives))
}

// groupedLike groups the thousands of the number in s the way n's text does, if it does: "$1427"
// becomes "$1,427" for an answer that writes "$1,472".
func groupedLike(n Number, s string) string {
	sep := ","
	if n.DecimalComma {
		sep = "."
	}
	if !strings.Contains(strings.TrimRight(n.Text, sep), sep) {
		return s
	}
	start := strings.IndexFunc(s, unicode.IsDigit)
	if start < 0 {
		return s
	}
	end := start
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	whole := s[start:end]
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + sep + whole[i:]
	}
	return s[:start] + whole + s[end:]
}

// Shown is the matched source value written the way the answer writes its number: "41.27%" for
// a source's 0.4127 against "41%", "£0.4719" for a derived 47.19p. Empty without a match.
func (m Mark) Shown() string {
	switch {
	case m.Match == nil:
		return ""
	case m.Kind == Date:
		return m.Match.Text
	case m.Match.How == AsIdentifier || m.Match.How == AsIDNumber:
		return valueCode(m.Match.Value)
	}
	return format(m.Number, m.Match.As)
}

// Rewritten says how the source value was rewritten to compare it with the answer's number:
// "0.4127 as a percentage", "-0.05 as a percentage, without its sign"; "" when it wasn't.
func (m Match) Rewritten() string {
	var parts []string
	if m.How != NoConversion {
		parts = append(parts, string(m.How))
	}
	if m.Unsigned {
		parts = append(parts, "without its sign")
	}
	if m.Brackets {
		parts = append(parts, "written in brackets")
	}
	if len(parts) == 0 {
		return ""
	}
	return m.BareText() + " " + strings.Join(parts, ", ")
}

// SourceText is the matched value as its source has it: "33p", "0.4127", "1.43 kWh".
func (v Value) SourceText() string {
	switch {
	case v.Text != "":
		return v.Text
	case v.Kind == Share:
		return format(Number{Kind: Plain, Decimals: 2}, v.Value)
	}
	return format(Number{Kind: v.Kind, Unit: v.Unit, Decimals: 2}, v.Value)
}

// BareText is the matched value as its source has it, without a unit: "47.3" in "47.3 pence as
// pounds", where the Conversion names the unit.
func (v Value) BareText() string {
	if v.Text != "" {
		return v.Text
	}
	return format(Number{Kind: Plain, Decimals: 2}, v.Value)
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
	case n.Kind == Multiple:
		return s + "×"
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
