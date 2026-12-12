package numcheck

import "testing"

func TestSigns(t *testing.T) {
	cases := []struct {
		name, text string
		want       []string // the numbers found, as written
		values     []float64
	}{
		{"hyphen-minus", "a change of -5%", []string{"-5%"}, []float64{-5}},
		{"minus sign", "a change of −5%", []string{"−5%"}, []float64{-5}},
		{"en dash as minus", "it fell to –12 °C", []string{"–12"}, []float64{-12}},
		{"before a currency", "a loss of -£12.50", []string{"-£12.50"}, []float64{-12.5}},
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
