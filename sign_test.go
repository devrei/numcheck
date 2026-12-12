package numcheck

import (
	"encoding/json"
	"testing"
)

func TestSigns(t *testing.T) {
	cases := []struct {
		name, text string
		want       []string // the numbers found, as written
		values     []float64
	}{
		{"hyphen-minus", "a change of -5%", []string{"-5%"}, []float64{-5}},
		{"minus sign", "a change of −5%", []string{"−5%"}, []float64{-5}},
		{"en dash as minus", "it fell to –12 °C", []string{"–12"}, []float64{-12}},
		{"no-break hyphen", "it fell to \u201140 °C", []string{"\u201140"}, []float64{-40}},
		{"before a currency", "a loss of -£12.50", []string{"-£12.50"}, []float64{-12.5}},
		{"currency before the sign", "balance £-12.50", []string{"£-12.50"}, []float64{-12.5}},
		{"code before the sign", "net USD -40", []string{"USD -40"}, []float64{-40}},
		{"plus", "up +5%", []string{"+5%"}, []float64{5}},
		{"at the start", "-3 kWh net", []string{"-3 kWh"}, []float64{-3}},
		{"in brackets", "net (-3 kWh)", []string{"-3 kWh"}, []float64{-3}},
		{"decimal comma", "Änderung: −1,5 %", []string{"−1,5 %"}, []float64{-1.5}},
		{"Arabic digits", "التغير −٥٪", []string{"−٥٪"}, []float64{-5}},
		{"full-width", "変化は－５％", []string{"－５％"}, []float64{-5}},
		{"minus word", "minus 3 kWh", []string{"minus 3 kWh"}, []float64{-3}},
		{"Russian minus word", "минус 5%", []string{"минус 5%"}, []float64{-5}},
		{"Korean minus word", "마이너스 5%", []string{"마이너스 5%"}, []float64{-5}},
		{"Chinese below zero", "零下5度", []string{"零下5"}, []float64{-5}},
		// Not signs.
		{"range", "from 4-7 p.m.", []string{"4", "7 p.m."}, []float64{16, 19}},
		{"no-break hyphen range", "from 4\u20117 p.m.", []string{"4", "7 p.m."}, []float64{16, 19}},
		{"spaced range", "from 4 – 7 p.m.", []string{"4", "7 p.m."}, []float64{16, 19}},
		{"sum", "10 - 3 = 7", []string{"10", "3", "7"}, []float64{10, 3, 7}},
		{"sum in words", "10 minus 3", []string{"10", "3"}, []float64{10, 3}},
		{"name", "COVID-19 cases", []string{"19"}, []float64{19}},
		{"dash in a sentence", "it costs – 5 pounds", []string{"5"}, []float64{5}},
		{"date", "on 2015-01-07", []string{"2015-01-07"}, []float64{0}},
		{"at least, in French", "au moins 5 cycles", []string{"5"}, []float64{5}},
	}
	for _, c := range cases {
		ns := Extract(c.text)
		if len(ns) != len(c.want) {
			t.Errorf("%s: %q gave %d numbers %+v, want %v", c.name, c.text, len(ns), ns, c.want)
			continue
		}
		for i, n := range ns {
			if n.Text != c.want[i] || n.Value != c.values[i] {
				t.Errorf("%s: got %q = %v, want %q = %v", c.name, n.Text, n.Value, c.want[i], c.values[i])
			}
		}
	}
}

// An answer that writes a sign must match it; one that doesn't may match a negative value
// ("fell 5%"), but a value with the same sign is preferred.
func TestCheckSigns(t *testing.T) {
	var data any
	json.Unmarshal([]byte(`{"change_share":-0.052,"net_kwh":-3.2,"saving_gbp":12.5}`), &data)
	sources := []Source{{Name: "t", Data: data}}
	answer := "Use fell 5.2%, or -5.2%; net -3.2 kWh. Not +5.2%, and a saving of -£12.50 is wrong."
	want := []string{
		"5.2% found (t: change_share, -0.052 as a percentage, without its sign)",
		"-5.2% found (t: change_share, -0.052 as a percentage)",
		"-3.2 kWh found (t: net_kwh)",
		"+5.2% not found; closest -5.2% (t: change_share, -0.052 as a percentage)",
		"-£12.50 not found; closest £12.5 (t: saving_gbp)",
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

// Money in brackets, "(£12.50)", may be a loss as accounts write it or an aside in prose: it
// matches a negative value without the doubt that its sign was left off, and a positive one too.
func TestCheckBrackets(t *testing.T) {
	var data any
	json.Unmarshal([]byte(`{"balance_gbp":-12.5,"fee_gbp":12}`), &data)
	sources := []Source{{Name: "t", Data: data}}
	want := map[string]string{
		"Balance (£12.50).":     "£12.50 found (t: balance_gbp, -12.5 written in brackets) high",
		"The fee (£12) is due.": "£12 found (t: fee_gbp) high",
		"Balance £12.50.":       "£12.50 found (t: balance_gbp, -12.5 without its sign) medium",
		"Balance (12.50).":      "12.50 found (t: balance_gbp, -12.5 without its sign) medium",
	}
	for answer, w := range want {
		m := Check(answer, sources)[0]
		if got := m.Explain() + " " + string(m.Confidence); got != w {
			t.Errorf("%s\n got  %q\n want %q", answer, got, w)
		}
	}
}
