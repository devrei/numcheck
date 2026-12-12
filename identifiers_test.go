package numcheck

import (
	"strings"
	"testing"
)

func TestIdentifiers(t *testing.T) {
	cases := []struct {
		in   string
		want []string // every number found, identifiers marked with a leading "id:"
	}{
		{"Order A-1043 has 3 items.", []string{"id:A-1043", "3"}},
		{"Only SKU20417 is left.", []string{"id:SKU20417"}},
		{"Ticket #1043, row 12", []string{"id:#1043", "12"}},
		{"See No. 1043 and Nr.2044 and № 3051.", []string{"id:No. 1043", "id:Nr.2044", "id:№ 3051"}},
		{"Parcel GB-123/456 arrives.", []string{"id:GB-123/456"}},
		{"Order a_1043.", []string{"id:a_1043"}},

		// too few digits, a version, or a quantity: as before
		{"A4 paper, MP3, COVID-19, #12", []string{"19", "12"}},
		{"v1.2.3 and v10.2.3", nil},
		{"EUR1200 in total", []string{"EUR1200"}},
		{"Order ٨١٠٤٣-A", []string{"٨١٠٤٣"}}, // a code must start with a letter
	}
	for _, c := range cases {
		var got []string
		for _, n := range Extract(c.in) {
			s := n.Text
			if n.Role == Identifier {
				s = "id:" + s
			}
			if c.in[n.Start:n.End] != n.Text {
				t.Errorf("%q: offsets %d-%d don't give %q", c.in, n.Start, n.End, n.Text)
			}
			got = append(got, s)
		}
		if strings.Join(got, " | ") != strings.Join(c.want, " | ") {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestIDKey(t *testing.T) {
	for in, want := range map[string]string{
		"A-1043": "A1043", "#a_1043": "A1043", "No. 1043": "1043", "№1043": "1043",
		" sku-20417 ": "SKU20417", "١٠٤٣": "1043",
	} {
		if got := idKey(in); got != want {
			t.Errorf("idKey(%q) = %q, want %q", in, got, want)
		}
	}
}
