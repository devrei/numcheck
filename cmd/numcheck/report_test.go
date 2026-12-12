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
		"3 numbers   ● 1 found   ● 1 near   ● 1 not found",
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

// Wide characters take two columns: Japanese wraps between them, and the notes line up.
func TestReportWide(t *testing.T) {
	answer := "標準プログラムは節能プログラムの2倍の電気を使い、使用の3分の1が夜に始まります。"
	sources := []numcheck.Source{{Name: "t", Data: map[string]any{"share": 0.3215, "wh": map[string]any{"eco": 700.0, "normal": 1432.0}}}}
	var b strings.Builder
	report(&b, newStyle(false), "answer.txt", []string{"t"}, answer, numcheck.Check(answer, sources), true, 30)
	out := b.String()

	for _, line := range strings.Split(out, "\n") {
		if strings.ContainsAny(line, "標夜") && textWidth(line) > len(margin)+30 {
			t.Errorf("line wider than 30 columns: %q", line)
		}
	}
	for _, want := range []string{"2倍¹", "3分の1²", "¹  2倍     derived", "²  3分の1  near"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}
