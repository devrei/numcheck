package numcheck

import (
	"strings"
	"testing"
)

func TestWordDates(t *testing.T) {
	cases := []struct {
		in   string
		want string // each date as text=ISO
	}{
		// scripts other than Latin
		{"2015年1月7日に", "2015年1月7日=2015-01-07"},                       // Japanese, Chinese
		{"1月7日", "1月7日=--01-07"},                                     // no year
		{"2015 年 1 月 7 号", "2015 年 1 月 7 号=2015-01-07"},              // Chinese, spaced
		{"2015년 1월 7일에", "2015년 1월 7일=2015-01-07"},                   // Korean
		{"7 января 2015 г.", "7 января 2015=2015-01-07"},             // Russian, genitive
		{"7 січня 2015 р.", "7 січня 2015=2015-01-07"},               // Ukrainian
		{"7 Ιανουαρίου 2015", "7 Ιανουαρίου 2015=2015-01-07"},        // Greek
		{"٧ يناير ٢٠١٥", "٧ يناير ٢٠١٥=2015-01-07"},                  // Arabic, Arabic digits
		{"7 בינואר 2015", "7 בינואר 2015=2015-01-07"},                // Hebrew
		{"7 जनवरी 2015", "7 जनवरी 2015=2015-01-07"},                  // Hindi
		{"৭ জানুয়ারি ২০১৫", "৭ জানুয়ারি ২০১৫=2015-01-07"},            // Bengali, with য় as one character
		{"7 ஜனவரி 2015", "7 ஜனவரி 2015=2015-01-07"},                  // Tamil
		{"7 มกราคม 2558", "7 มกราคม 2558=2015-01-07"},                // Thai, Buddhist era
		{"7 มกราคม พ.ศ. 2558", "7 มกราคม พ.ศ. 2558=2015-01-07"},      // Thai, era named
		{"2015 ж. 7 қаңтар", "2015 ж. 7 қаңтар=2015-01-07"},          // Kazakh, year first
		{"7 იანვარი, 2015", "7 იანვარი, 2015=2015-01-07"},            // Georgian
		{"ngày 7 tháng 1 năm 2015", "7 tháng 1 năm 2015=2015-01-07"}, // Vietnamese

		// Tagalog
		{"noong Enero 7, 2015", "Enero 7, 2015=2015-01-07"},
		{"ika-7 ng Enero 2015", "ika-7 ng Enero 2015=2015-01-07"},
		{"sa 7 Disyembre", "7 Disyembre=--12-07"},

		// Latin
		{"on 7 January 2015", "7 January 2015=2015-01-07"},
		{"January 7th, 2015", "January 7th, 2015=2015-01-07"},
		{"the 7th of January", "7th of January=--01-07"},
		{"am 7. Januar 2015", "7. Januar 2015=2015-01-07"},
		{"7 de enero de 2015", "7 de enero de 2015=2015-01-07"},
		{"le 1er janvier", "1er janvier=--01-01"},
		{"2015. január 7.", "2015. január 7.=2015-01-07"}, // Hungarian
		{"Dec 5, 2025", "Dec 5, 2025=2025-12-05"},
		{"07-Jan-2015", "07-Jan-2015=2015-01-07"},

		// not dates
		{"set 5 timers", ""},       // an abbreviation without a year
		{"it ran out 3 times", ""}, // ditto
		{"31 April 2015", ""},      // no such day
		{"29 February 2015", ""},
		{"29 February", "29 February=--02-29"}, // no year: may be a leap year
		{"7 Marchetti", ""},
		{"listopad 5", ""}, // October or November, depending on the language
	}
	for _, c := range cases {
		var got []string
		for _, n := range Extract(c.in) {
			if n.Kind == Date {
				got = append(got, n.Text+"="+n.ISO)
				if c.in[n.Start:n.End] != n.Text {
					t.Errorf("%q: offsets %d-%d don't give %q", c.in, n.Start, n.End, n.Text)
				}
			}
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%q: got %q, want %q", c.in, g, c.want)
		}
	}
}

func TestDatesMatchAcrossForms(t *testing.T) {
	src := []Source{{Name: "s", Data: map[string]any{"due": "2015-01-07T09:00:00Z"}}}
	for _, answer := range []string{"Due 7 January 2015.", "Due 2015年1月7日.", "Due ika-7 ng Enero.", "Due 7 มกราคม 2558."} {
		ms := Check(answer, src)
		if len(ms) != 1 || ms[0].Status != Found {
			var got []string
			for _, m := range ms {
				got = append(got, m.Explain())
			}
			t.Errorf("%q: %v", answer, got)
		}
	}
}

func TestEraDates(t *testing.T) {
	cases := []struct {
		in   string
		want string // each date as text=ISO
	}{
		// eras
		{"令和7年1月7日", "令和7年1月7日=2025-01-07"},
		{"平成27年1月7日", "平成27年1月7日=2015-01-07"},
		{"令和元年5月1日", "令和元年5月1日=2019-05-01"},
		{"民國104年1月7日", "民國104年1月7日=2015-01-07"},
	}
	for _, c := range cases {
		var got []string
		for _, n := range Extract(c.in) {
			if n.Kind == Date {
				got = append(got, n.Text+"="+n.ISO)
			}
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%q: got %q, want %q", c.in, g, c.want)
		}
	}
}
