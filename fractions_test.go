package numcheck

import (
	"encoding/json"
	"testing"
)

func TestFractionsAndMultiples(t *testing.T) {
	cases := []struct {
		lang, text string
		want       string // the number found, as written; "" for none
		kind       Kind
		value      float64
	}{
		// Fractions in words are approximate percentages.
		{"English third", "a third of runs start late", "a third", Percent, 33},
		{"English half of", "half of the runs", "half of", Percent, 50},
		{"English two thirds", "two thirds start early", "two thirds", Percent, 67},
		{"German", "die Hälfte der Läufe", "die Hälfte", Percent, 50},
		{"French", "un tiers des cycles", "un tiers", Percent, 33},
		{"Russian", "половина запусков", "половина", Percent, 50},
		{"Korean, with a particle", "절반이 저녁에", "절반", Percent, 50},
		{"Japanese, with a particle", "半分が夜", "半分", Percent, 50},
		{"Chinese", "一半在晚上", "一半", Percent, 50},
		// Fractions as parts.
		{"Japanese parts", "3分の1が夜", "3分の1", Percent, 33},
		{"Chinese parts in numerals", "三分之一在晚上", "三分之一", Percent, 33},
		{"Korean parts", "3분의 1", "3분의 1", Percent, 33},
		{"Chinese percent in numerals", "百分之四十一", "百分之四十一", Percent, 41},
		// Tenths.
		{"Japanese tenths", "3割が夜", "3割", Percent, 30},
		// Multiples.
		{"English twice as", "twice as much as before", "twice", Multiple, 2},
		{"English times more", "3 times more energy", "3 times", Multiple, 3},
		{"French", "le double de l'énergie", "le double", Multiple, 2},
		{"Japanese", "2倍の電気", "2倍", Multiple, 2},
		{"Korean", "2배 더", "2배", Multiple, 2},
		{"x", "about 3x the cost", "3x", Multiple, 3},
		{"German -fach", "3-fach so viel", "3-fach", Multiple, 3},
		// Counts, not fractions or multiples.
		{"times a week", "3 times a week", "3", Plain, 3},
		// An amount times something stays an amount.
		{"money times", "$100 times the number of passengers", "$100", Money, 100},
		{"money ×", "£5× the fee", "£5", Money, 5},
		{"twice a week", "twice a week", "", "", 0},
		{"the third time", "the third time", "", "", 0},
		{"behalf", "on behalf of", "", "", 0},
		{"halfway", "halfway there", "", "", 0},
	}
	for _, c := range cases {
		ns := Extract(c.text)
		if c.want == "" {
			if len(ns) != 0 {
				t.Errorf("%s: %q gave %+v, want nothing", c.lang, c.text, ns)
			}
			continue
		}
		if len(ns) != 1 {
			t.Errorf("%s: %q gave %d numbers %+v, want %q", c.lang, c.text, len(ns), ns, c.want)
			continue
		}
		if n := ns[0]; n.Text != c.want || n.Kind != c.kind || n.Value != c.value {
			t.Errorf("%s: got %q %s %v, want %q %s %v", c.lang, n.Text, n.Kind, n.Value, c.want, c.kind, c.value)
		}
	}
}

// A fraction in words is found near the share it rounds; a multiple is found as one value divided
// by another.
func TestCheckFractionsAndMultiples(t *testing.T) {
	var data any
	json.Unmarshal([]byte(`{"shares":{"evening":0.3215},"wh":{"eco":700,"normal":1432}}`), &data)
	sources := []Source{{Name: "timing", Data: data}}
	answer := "About a third run in the evening, and a normal run uses twice as much as eco."
	want := []string{
		"a third near 32.15% (read as 33%; timing: shares.evening, 0.3215 as a percentage)",
		"twice derived: 1432 Wh ÷ 700 Wh = 2.05× (read as 2×; timing: wh.normal ÷ wh.eco)",
	}
	marks := Check(answer, sources)
	if len(marks) != len(want) {
		for _, m := range marks {
			t.Log(m.Explain())
		}
		t.Fatalf("got %d marks, want %d", len(marks), len(want))
	}
	for i, m := range marks {
		if got := m.Explain(); got != want[i] {
			t.Errorf("#%d: got  %q\n          want %q", i, got, want[i])
		}
	}
}
