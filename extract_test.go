package numcheck

import "testing"

func TestExtract(t *testing.T) {
	type want struct {
		text     string
		value    float64
		decimals int
		kind     Kind
		unit     string
		approx   bool
	}
	cases := []struct {
		in   string
		want []want
	}{
		{"It used 1.43 kWh a day.", []want{{"1.43 kWh", 1.43, 2, Plain, "kWh", false}}},
		{"roughly 41 % of uses", []want{{"41 %", 41, 0, Percent, "", true}}},
		{"£0.47 per cycle at 33p", []want{{"£0.47", 0.47, 2, Money, "£", false}, {"33p", 33, 0, Money, "p", false}}},
		{"£1,250 a year", []want{{"£1,250", 1250, 0, Money, "£", false}}},
		{"during the 4‑7 p.m. peak", []want{{"4", 16, 0, Time, "", false}, {"7 p.m.", 19, 0, Time, "", false}}},
		{"the 16:00-19:00 peak", []want{{"16:00", 16, 0, Time, "", false}, {"19:00", 19, 0, Time, "", false}}},
		{"between 30-40%", []want{{"30", 30, 0, Percent, "", false}, {"40%", 40, 0, Percent, "", false}}},
		{"2–5 € each", []want{{"2", 2, 0, Money, "€", false}, {"5 €", 5, 0, Money, "€", false}}},        // a currency after is shared
		{"Option 2 - $500", []want{{"2", 2, 0, Plain, "", false}, {"$500", 500, 0, Money, "$", false}}}, // before, it is not
		{"about 2-3 kWh", []want{{"2", 2, 0, Plain, "kWh", true}, {"3 kWh", 3, 0, Plain, "kWh", true}}},
		{"on 2015-01-07, home 2", []want{{"2015-01-07", 0, 0, Date, "", false}, {"2", 2, 0, Plain, "", false}}},
		{"A4 paper, v1.2.3, COVID19", nil},
		{"It ran 3 times.", []want{{"3", 3, 0, Plain, "", false}}},
		{"12 a.m. and 12 p.m.", []want{{"12 a.m.", 0, 0, Time, "", false}, {"12 p.m.", 12, 0, Time, "", false}}},
		{"Departure 06:00 PM, back by 9 A.M.", []want{{"06:00 PM", 18, 0, Time, "", false}, {"9 A.M.", 9, 0, Time, "", false}}},
		{"from 4-7 PM", []want{{"4", 16, 0, Time, "", false}, {"7 PM", 19, 0, Time, "", false}}},
		{"4 people", []want{{"4", 4, 0, Plain, "", false}}},
		{"Итого 1 234,5 кВт·ч", []want{{"1 234,5 кВт·ч", 1234.5, 1, Plain, "kWh", false}}},
		{"population 1 234 567", []want{{"1 234 567", 1234567, 0, Plain, "", false}}},
		{"3 120 kWh", []want{{"3 120 kWh", 3120, 0, Plain, "kWh", false}}}, // a unit follows: one number
		{"days 3 120", []want{{"3", 3, 0, Plain, "", false}, {"120", 120, 0, Plain, "", false}}},
	}
	for _, c := range cases {
		got := Extract(c.in)
		if len(got) != len(c.want) {
			t.Errorf("%q: got %d numbers %+v, want %d", c.in, len(got), got, len(c.want))
			continue
		}
		for i, w := range c.want {
			g := got[i]
			if g.Text != w.text || g.Value != w.value || g.Decimals != w.decimals || g.Kind != w.kind || g.Unit != w.unit || g.Approx != w.approx {
				t.Errorf("%q #%d: got %+v, want %+v", c.in, i, g, w)
			}
			if c.in[g.Start:g.End] != g.Text {
				t.Errorf("%q #%d: offsets %d-%d don't give %q", c.in, i, g.Start, g.End, g.Text)
			}
		}
	}
}
