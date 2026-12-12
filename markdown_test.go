package numcheck

import (
	"strings"
	"testing"
)

func TestListMarkers(t *testing.T) {
	cases := []struct {
		in   string
		want string // the numbers read, joined by "|"
	}{
		{"1. Blue, $53.27\n2. Red, $53.48", "$53.27|$53.48"},
		{"Options:\n  10) the 3 kWh one", "3 kWh"},
		{"## 2. Returns\n> 1. quoted", ""},
		{"**1.** $5\n*2.* item", "$5"},
		{"1.\n2.", ""},

		// not list markers: mid-line, no space after, a decimal, a date
		{"Order 3. Then more", "3"},
		{"1.5 hours", "1.5"},
		{"07.01.2015 is the day", "07.01.2015"},
		{"2015. január 7. a nap", "2015. január 7."},
		{"3.Then", "3"},
	}
	for _, c := range cases {
		var got []string
		for _, n := range Extract(c.in) {
			got = append(got, n.Text)
		}
		if s := strings.Join(got, "|"); s != c.want {
			t.Errorf("Extract(%q) = %q, want %q", c.in, s, c.want)
		}
	}
}
