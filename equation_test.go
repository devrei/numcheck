package numcheck

import (
	"encoding/json"
	"testing"
)

func TestEquations(t *testing.T) {
	var data any
	json.Unmarshal([]byte(`{"certificates":[500,250,250],"gift_cards":[198,129],"fare":1625,"business":304,"legs":[464,202],"rate":0.2}`), &data)
	sources := []Source{{Name: "t", Data: data}}
	cases := []struct {
		answer string
		want   map[string]string // a number's text: what Explain gives, then its confidence
	}{
		{"Gift cards: $198 + $129 = $327.", map[string]string{
			"$327": "$327 derived: $198 + $129 = $327 (worked out in the answer) high"}},
		{"Gift cards total $327 ($198 + $129).", map[string]string{
			"$327": "$327 derived: $198 + $129 = $327 (worked out in the answer) high"}},
		{"Total ($198 + $129 = $327).", map[string]string{
			"$327": "$327 derived: $198 + $129 = $327 (worked out in the answer) high"}}, // the bracket is the sentence's
		{"**Outbound**: ($464 + $202) × 3 = $1,998", map[string]string{
			"$1,998": "$1,998 derived: ($464 + $202) × 3 = $1,998 (worked out in the answer) medium"}},
		{"Fare: $1,625 x 2 passengers = $3,250", map[string]string{
			"$3,250": "$3,250 derived: $1,625 x 2 passengers = $3,250 (worked out in the answer) medium"}},
		{"**$1,625** − **$198** = **$1,427**", map[string]string{
			"$1,427": "$1,427 derived: $1,625 − $198 = $1,427 (worked out in the answer) high"}},
		{"Remaining: $1,625 - $198 = $1,472.", map[string]string{
			"$1,472": "$1,472 miscalculated: $1,625 - $198 is $1,427 "}},
		{"Found anyway: $500 + $129 = $1,625.", map[string]string{
			"$1,625": "$1,625 miscalculated: $500 + $129 is $629 "}}, // wrong even where a value gives it
		{"Total available: $1,327. Remaining: $1,625 - $1,327 = $298.", map[string]string{
			"$298": "$298 near $304 (t: business) "}}, // it adds up, but $1,327 traces to nothing
		{"Gift cards: $198 + $129 = $327. You pay $1,625 - $327 = $1,298.", map[string]string{
			"$1,298": "$1,298 derived: $1,625 - $327 = $1,298 (worked out in the answer) high"}}, // the repeated $327 traces
		// Left alone ("-": no Equation): a sum read wrongly would blame the model for nothing.
		{"2 bags ($50 + $50)", map[string]string{"2": "-"}},                                         // money breaking down a count
		{"About $198 + $129 = $330.", map[string]string{"$330": "-"}},                               // hedged
		{"20% of $1,625 = $325", map[string]string{"$325": "-"}},                                    // a percentage
		{"Totals: $198 + $129) = $327", map[string]string{"$327": "-"}},                             // brackets that don't balance
		{"Refund to the card ending in 6918 (5-7 business days).", map[string]string{"6918": "-"}},  // a range
		{"= ($282 + $443) - ($323 + $180) = $725 - $503 = $222", map[string]string{"$725": "-"}},    // more working follows
		{"Option 2: $1,625 = the fare", map[string]string{"$1,625": "$1,625 found (t: fare) high"}}, // one number is no working
	}
	for _, c := range cases {
		for _, m := range Check(c.answer, sources) {
			want, ok := c.want[m.Text]
			if !ok {
				continue
			}
			if want == "-" {
				if m.Equation != nil {
					t.Errorf("%s: %s got a sum: %+v", c.answer, m.Text, *m.Equation)
				}
				continue
			}
			if got := m.Explain() + " " + string(m.Confidence); got != want {
				t.Errorf("%s\n  got  %q\n  want %q", c.answer, got, want)
			}
		}
	}
}
