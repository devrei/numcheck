package numcheck

import (
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	cases := []struct {
		lang, text, want string
		value            float64
		kind             Kind
		approx           bool
	}{
		{"German percent, hedge", "etwa 41 Prozent", "41 Prozent", 41, Percent, true},
		{"French percent, hedge", "environ 41 pour cent", "41 pour cent", 41, Percent, true},
		{"Spanish", "alrededor de 41 por ciento", "41 por ciento", 41, Percent, true},
		{"Russian", "около 41 процента", "41 процента", 41, Percent, true},
		{"Polish", "około 41 procent", "41 procent", 41, Percent, true},
		{"Turkish, word first", "yaklaşık yüzde 41", "41", 41, Percent, true},
		{"Indonesian", "sekitar 41 persen", "41 persen", 41, Percent, true},
		{"Filipino", "mga 41 porsyento", "41 porsyento", 41, Percent, true},
		{"Vietnamese", "khoảng 41 phần trăm", "41 phần trăm", 41, Percent, true},
		{"Arabic", "حوالي ٤١ في المئة", "٤١ في المئة", 41, Percent, true},
		{"Persian", "حدود ۴۱ درصد", "۴۱ درصد", 41, Percent, true},
		{"Hindi", "लगभग 41 प्रतिशत", "41 प्रतिशत", 41, Percent, true},
		{"Thai", "ประมาณ 41 เปอร์เซ็นต์", "41 เปอร์เซ็นต์", 41, Percent, true},
		{"Korean, hedge after", "41퍼센트 정도", "41퍼센트", 41, Percent, true},
		{"Japanese, hedge after", "41%ほど", "41%", 41, Percent, true},
		{"Chinese, hedge after", "41%左右", "41%", 41, Percent, true},
		{"German clock", "um 16 Uhr", "16 Uhr", 16, Time, false},
		{"French clock", "à 16h30", "16h30", 16.5, Time, false},
		{"Japanese clock, afternoon", "午後4時から", "4時", 16, Time, false},
		{"Korean clock, afternoon", "오후 4시에", "4시", 16, Time, false},
		{"Korean hours, not a clock", "3시간 동안", "3시", 3, Plain, false},
		{"Vietnamese clock", "lúc 16 giờ", "16 giờ", 16, Time, false},
		{"English hedge still works", "roughly 41%", "41%", 41, Percent, true},
		{"not a hedge inside a word", "handsome 41%", "41%", 41, Percent, false},
	}
	for _, c := range cases {
		ns := Extract(c.text)
		if len(ns) == 0 {
			t.Errorf("%s: no number in %q", c.lang, c.text)
			continue
		}
		n := ns[0]
		if n.Text != c.want || n.Value != c.value || n.Kind != c.kind || n.Approx != c.approx {
			t.Errorf("%s: got %q = %v (%s, approx %v), want %q = %v (%s, approx %v)", c.lang, n.Text, n.Value, n.Kind, n.Approx, c.want, c.value, c.kind, c.approx)
		}
	}
}

func TestLookBack(t *testing.T) {
	// Every word looked for before a number fits in lookBack, with room for the character
	// before it and a few spaces.
	for _, list := range [][]string{hedgesBefore, afternoonBefore, percentWordsBefore, minusWords} {
		for _, w := range list {
			if len(w)+8 > lookBack {
				t.Errorf("%q is %d bytes; lookBack %d leaves too little room", w, len(w), lookBack)
			}
		}
	}

	// Words just before a number are still read at the end of a long text.
	long := strings.Repeat("Policy text, 12 rules. ", 2000)
	ns := Extract(long + "about 41%, minus 3 kWh, 오후 4시")
	got := ns[len(ns)-3:]
	if !got[0].Approx || got[0].Value != 41 {
		t.Errorf("hedge: got %+v", got[0])
	}
	if got[1].Value != -3 || got[1].Text != "minus 3 kWh" {
		t.Errorf("minus word: got %+v", got[1])
	}
	if got[2].Value != 16 {
		t.Errorf("afternoon: got %+v", got[2])
	}
}
