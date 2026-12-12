package numcheck

import "testing"

func TestDigits(t *testing.T) {
	cases := []struct {
		in       string
		value    float64
		decimals int
		comma    bool
		other    float64 // 0: no other reading
		shows    decimalMark
	}{
		{"1,5", 1.5, 1, true, 0, ','},
		{"0,500", 0.5, 3, true, 0, ','},
		{"1234,567", 1234.567, 3, true, 0, ','},
		{"1,234", 1234, 0, false, 1.234, 0},
		{"1.234", 1.234, 3, false, 1234, 0},
		{"1,234.56", 1234.56, 2, false, 0, '.'},
		{"1.234,56", 1234.56, 2, true, 0, ','},
		{"1,234,567", 1234567, 0, false, 0, '.'},
		{"1.234.567", 1234567, 0, true, 0, ','},
		{"1,00,000", 100000, 0, false, 0, '.'},
		{"1\u00a0234,5", 1234.5, 1, true, 0, ','},
		{"1'234.5", 1234.5, 1, false, 0, '.'},
		{"12", 12, 0, false, 0, 0},
		{"1 234 567", 1234567, 0, false, 0, 0},
		{"1 234,5", 1234.5, 1, true, 0, markComma},
	}
	for _, c := range cases {
		var n Number
		n.setDigits(c.in)
		other := 0.0
		if n.Other != nil {
			other = n.Other.Value
		}
		if n.Value != c.value || n.Decimals != c.decimals || n.DecimalComma != c.comma || other != c.other || n.shows != c.shows {
			t.Errorf("%q: got %v (%d decimals, comma %v, other %v, shows %q)", c.in, n.Value, n.Decimals, n.DecimalComma, other, n.shows)
		}
	}
}

func TestDecimalOption(t *testing.T) {
	sources := []Source{{Name: "t", Data: map[string]any{"a_kwh": 1.234}}}
	if m := CheckWith("1,234 kWh", sources, Options{Decimal: DecimalComma}); m[0].Status != Found || m[0].Ambiguous {
		t.Errorf("comma option: got %s, ambiguous %v", m[0].Explain(), m[0].Ambiguous)
	}
	if m := CheckWith("1,234 kWh", sources, Options{Decimal: DecimalPoint}); m[0].Status != NotFound {
		t.Errorf("point option: got %s", m[0].Explain())
	}
	m := Check("1,234 kWh", sources)
	if m[0].Status != Found || !m[0].Ambiguous || m[0].Explain() != "1,234 kWh found (read as 1.234; t: a_kwh)" {
		t.Errorf("auto: got %s", m[0].Explain())
	}
}

// An amount of money has no three-decimal reading, so "$1,000" and "€1.234" are read one way, and
// settle the other numbers in the answer.
func TestMoneyReadings(t *testing.T) {
	cases := []struct {
		text  string
		texts []string
		want  []float64
	}{
		{"It costs $1,000.", []string{"$1,000"}, []float64{1000}},
		{"Es kostet 1.234 €.", []string{"1.234 €"}, []float64{1234}},
		{"$1,327 for 1,250 kWh", []string{"$1,327", "1,250 kWh"}, []float64{1327, 1250}},
		{"1.234 € für 1.250 kWh", []string{"1.234 €", "1.250 kWh"}, []float64{1234, 1250}},
		{"1,250 kWh", []string{"1,250 kWh"}, []float64{1250}}, // not money: still read two ways
	}
	for _, c := range cases {
		ns := settle(Extract(c.text), DecimalAuto)
		for i, n := range ns {
			if n.Text != c.texts[i] || n.Value != c.want[i] {
				t.Errorf("%s: #%d got %q = %v, want %q = %v", c.text, i, n.Text, n.Value, c.texts[i], c.want[i])
			}
			if (n.Other != nil) != (c.text == "1,250 kWh") {
				t.Errorf("%s: %q other reading %+v", c.text, n.Text, n.Other)
			}
		}
	}
}
