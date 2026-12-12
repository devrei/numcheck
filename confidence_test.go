package numcheck

import (
	"fmt"
	"testing"
)

func TestConfidence(t *testing.T) {
	src := []Source{{Name: "s", Data: map[string]any{
		"total_gbp": 42.5, "share_of_uses": 0.41, "items": 12.0, "rate": 0.32, "kwh": 3.0, "runs": 3.0,
		"change_pct": -5.0, "order_id": 1043.0, "due": "2015-01-07", "count_a": 250.0, "count_b": 250.0, "x": 0.5,
	}}}
	for _, c := range []struct {
		answer string
		want   string // confidence, then doubts
	}{
		{"It cost £42.50.", "high []"},
		{"41% of uses.", "high []"}, // a typed share: few digits don't matter
		{"32% of the time.", "medium [converted though the source gives no unit few digits shown]"},
		{"12 items.", "medium [few digits shown]"},    // one step is 8% of 12
		{"Half: 0.5.", "low [very few digits shown]"}, // one step is 20% of 0.5
		{"Use fell 5%.", "medium [sign left off]"},
		{"Order 1043.", "medium [a bare number matched an identifier]"},
		{"Order #1043.", "high []"},
		{"Due 7 January.", "medium [no year given]"},
		{"Due 7 January 2015.", "high []"},
		{"It ran 3 times.", "low [a single digit]"},
		{"250 of them.", "medium [given by more than one value]"},
		{"About £60.", ""}, // not found: no confidence
	} {
		ms := Check(c.answer, src)
		if len(ms) != 1 {
			t.Fatalf("%q: got %d marks", c.answer, len(ms))
		}
		got := ""
		if ms[0].Confidence != "" {
			got = fmt.Sprintf("%s %v", ms[0].Confidence, ms[0].Doubts)
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q (%s)", c.answer, got, c.want, ms[0].Explain())
		}
	}
}
