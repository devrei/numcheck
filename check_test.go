package numcheck

import (
	"encoding/json"
	"testing"
)

func TestCheckExplain(t *testing.T) {
	var data any
	json.Unmarshal([]byte(`{"wh_per_use":1432,"shares":{"before":0.4127,"in":0.3215,"after":0.2658},"price_p":33,"cost_p":47.3,"peak":[16,19]}`), &data)
	sources := []Source{{Name: "timing", Data: data}}
	answer := "About 1.43 kWh a use; 42% start before 4 p.m., 32% in the peak and 26% after. It costs £0.47 a use, or £412 a year."
	want := []string{
		"1.43 kWh found (timing: wh_per_use, 1432 Wh as kWh)",
		"42% near 41.27% (timing: shares.before, 0.4127 as a percentage)",
		"4 p.m. found (timing: peak[0])",
		"32% found (timing: shares.in, 0.3215 as a percentage)",
		"26% near 26.58% (timing: shares.after, 0.2658 as a percentage)",
		"£0.47 found (timing: cost_p, 47.3 pence as pounds)",
		"£412 not found; closest £0.47 (timing: cost_p, 47.3 pence as pounds)",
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
