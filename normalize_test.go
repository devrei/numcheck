package numcheck

import "testing"

// TestScripts reads the same figures written in each script's digits.
func TestScripts(t *testing.T) {
	cases := []struct {
		script, text, want string // want: the first number's text as written
		value              float64
		kind               Kind
	}{
		{"Arabic-Indic", "استهلك ٤١٪ من الطاقة", "٤١٪", 41, Percent},
		{"Arabic separators", "الفاتورة ١٬٢٣٤٫٥ جنيه", "١٬٢٣٤٫٥", 1234.5, Plain},
		{"Persian", "مصرف ۱۲٫۵ کیلووات", "۱۲٫۵", 12.5, Plain},
		{"Devanagari", "बिजली की खपत ४१% रही", "४१%", 41, Percent},
		{"Bengali", "খরচ ৪১% বেড়েছে", "৪১%", 41, Percent},
		{"Gurmukhi", "ਖਪਤ ੪੧% ਸੀ", "੪੧%", 41, Percent},
		{"Gujarati", "વપરાશ ૪૧% હતો", "૪૧%", 41, Percent},
		{"Tamil", "நுகர்வு ௪௧% ஆகும்", "௪௧%", 41, Percent},
		{"Telugu", "వినియోగం ౪౧% ఉంది", "౪౧%", 41, Percent},
		{"Kannada", "ಬಳಕೆ ೪೧% ಆಗಿದೆ", "೪೧%", 41, Percent},
		{"Malayalam", "ഉപയോഗം ൪൧% ആണ്", "൪൧%", 41, Percent},
		{"Odia", "ବ୍ୟବହାର ୪୧% ଥିଲା", "୪୧%", 41, Percent},
		{"Thai, no spaces", "ใช้ไฟประมาณ๔๑%", "๔๑%", 41, Percent},
		{"Lao", "ໃຊ້ ໔໑%", "໔໑%", 41, Percent},
		{"Khmer", "ប្រើ ៤១%", "៤១%", 41, Percent},
		{"Myanmar", "သုံးစွဲမှု ၄၁%", "၄၁%", 41, Percent},
		{"Tibetan", "༤༡%", "༤༡%", 41, Percent},
		{"Mongolian", "᠔᠑%", "᠔᠑%", 41, Percent},
		{"full-width, Japanese", "約４１％が夕方です", "４１％", 41, Percent},
		{"ASCII digits in Chinese", "约41%在晚上", "41%", 41, Percent},
	}
	for _, c := range cases {
		ns := Extract(c.text)
		if len(ns) == 0 {
			t.Errorf("%s: no number in %q", c.script, c.text)
			continue
		}
		n := ns[0]
		if n.Text != c.want || n.Value != c.value || n.Kind != c.kind {
			t.Errorf("%s: got %q = %v (%s), want %q = %v (%s)", c.script, n.Text, n.Value, n.Kind, c.want, c.value, c.kind)
		}
		if c.text[n.Start:n.End] != n.Text {
			t.Errorf("%s: offsets %d-%d don't give %q", c.script, n.Start, n.End, n.Text)
		}
	}
}

func TestDigitValue(t *testing.T) {
	for _, r := range []rune{'0', '٠', '۰', '०', '০', '๐', '０', '𝟎', '𝟘'} {
		for i := range rune(10) {
			if got := digitValue(r + i); got != int(i) {
				t.Errorf("%U: got %d, want %d", r+i, got, i)
			}
		}
	}
}

func TestDateInArabicDigits(t *testing.T) {
	m := Check("في ٢٠١٥-٠١-٠٧", []Source{{Name: "t", Data: map[string]any{"day": "2015-01-07"}}})
	if len(m) != 1 || m[0].Status != Found {
		t.Errorf("got %+v", m)
	}
}
