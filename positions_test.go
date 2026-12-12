package numcheck

import (
	"fmt"
	"strings"
	"testing"
)

func TestPositions(t *testing.T) {
	cases := []struct {
		in   string
		want string // each number as text=ISO, positions only
	}{
		{"2015-01-07", "2015-01-07=2015-01-07"},
		{"at 2025-03-04T14:30:00Z", "2025-03-04=2025-03-04 14:30:00Z=14:30:00"},
		{"2025-03-04T14:30:00.250+09:00.", "2025-03-04=2025-03-04 14:30:00.250+09:00=14:30:00"},
		{"2025-03-04 14:30", "2025-03-04=2025-03-04 14:30=14:30"},
		{"at 14:30:15 sharp", "14:30:15=14:30:15"},
		{"from 4 p.m. to 16時", "4 p.m.=16:00 16時=16:00"},
		{"at 9:05:30", "9:05:30=09:05:30"},
		{"the 16:00‑19:00 peak", "16:00=16:00 19:00=19:00"},
		{"٢٠١٥-٠١-٠٧", "٢٠١٥-٠١-٠٧=2015-01-07"},

		// not positions
		{"2015-13-45", ""},  // no 13th month: nothing is read inside it either
		{"25:61:00", ""},    // out of range
		{"x2015-01-07", ""}, // part of a code
	}
	for _, c := range cases {
		var got []string
		for _, n := range Extract(c.in) {
			if n.Role != Position {
				continue
			}
			got = append(got, fmt.Sprintf("%s=%s", n.Text, n.ISO))
			if c.in[n.Start:n.End] != n.Text {
				t.Errorf("%q: offsets %d-%d don't give %q", c.in, n.Start, n.End, n.Text)
			}
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%q: got %q, want %q", c.in, g, c.want)
		}
	}
}

func TestDateMatchesByISO(t *testing.T) {
	src := []Source{{Name: "log", Data: map[string]any{"at": "2025-03-04T14:30:00Z"}}}
	for _, m := range Check("It ran on ٢٠٢٥-٠٣-٠٤ at 14:30.", src) {
		if m.Status != Found {
			t.Errorf("%s", m.Explain())
		}
	}
}

func TestCompareTime(t *testing.T) {
	src := []Source{{Name: "s", Data: map[string]any{"start": "2025-03-04T23:55:20Z"}}}
	for answer, want := range map[string]Status{
		"at 23:55":        Found,
		"at 23:55:20":     Found,
		"at 23:55:40":     Near,     // a second answer shows seconds: 20 s off is near
		"at 00:05":        Near,     // ten minutes, across midnight
		"at 00:20":        NotFound, // 25 minutes
		"at around 00:20": Near,     // hedged: within half an hour
		"at 11:55 p.m.":   Found,
		"at 23:00":        NotFound,
	} {
		var got []Status
		for _, m := range Check(answer, src) {
			if m.Kind == Time {
				got = append(got, m.Status)
			}
		}
		if len(got) != 1 || got[0] != want {
			t.Errorf("%q: got %v, want %s", answer, got, want)
		}
	}
}
