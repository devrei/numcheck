package numcheck

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestCases runs testdata/cases.json, the cases every implementation must pass.
func TestCases(t *testing.T) {
	raw, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Cases []struct {
			Name    string   `json:"name"`
			Answer  string   `json:"answer"`
			Sources []Source `json:"sources"`
			Expect  []struct {
				Text   string `json:"text"`
				Status Status `json:"status"`
			} `json:"expect"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	for _, c := range file.Cases {
		t.Run(c.Name, func(t *testing.T) {
			marks := Check(c.Answer, c.Sources)
			var got []string
			for _, m := range marks {
				got = append(got, m.Explain())
			}
			if len(marks) != len(c.Expect) {
				t.Fatalf("got %d numbers, want %d:\n%s", len(marks), len(c.Expect), strings.Join(got, "\n"))
			}
			for i, e := range c.Expect {
				// A case may give only the status, when the text is plain from the answer.
				if (e.Text != "" && strings.TrimSpace(marks[i].Text) != e.Text) || marks[i].Status != e.Status {
					t.Errorf("#%d: got %s; want %q %s", i, got[i], e.Text, e.Status)
				}
			}
		})
	}
}
