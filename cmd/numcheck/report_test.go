package main

import (
	"strings"
	"testing"

	"github.com/devrei/numcheck"
)

func TestReport(t *testing.T) {
	answer := "It peaks at 4 p.m. and uses about 42 % of its energy then.\n\nIt costs £412 a year."
	sources := []numcheck.Source{{Name: "timing", Data: map[string]any{"peak_hour": 16.0, "share_in_peak": 0.41, "cost_gbp": 166.7}}}
	var b strings.Builder
	report(&b, newStyle(false), "answer.txt", []string{"timing"}, answer, numcheck.Check(answer, sources), false, 30)
	out := b.String()

	for _, want := range []string{
		"numcheck  answer.txt checked against timing",
		"42 %¹", "£412²",
		"¹  42 %  near       41%  timing › share_in_peak",
		"²  £412  not found  closest £166.7  timing › cost_gbp",
		"3 numbers   ● 1 found   ● 0 weak   ● 0 derived   ● 1 near   ● 1 not found",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasSuffix(line, " 4") || strings.HasPrefix(strings.TrimSpace(line), "p.m.") {
			t.Errorf("4 p.m. split across lines: %q", line)
		}
		if strings.HasPrefix(line, "  It") && len([]rune(line)) > 32 {
			t.Errorf("line longer than the width: %q", line)
		}
	}
	if !strings.Contains(out, "then.\n\n  It costs") {
		t.Errorf("paragraph break lost")
	}
}
