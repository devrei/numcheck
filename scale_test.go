package numcheck

import "testing"

func TestScaleWords(t *testing.T) {
	cases := []struct {
		lang, text, want string
		value            float64
		scale            float64
		kind             Kind
		unit             string
	}{
		{"English", "about 1.5 million homes", "1.5 million", 1.5e6, 1e6, Plain, ""},
		{"English money", "it cost £2.4bn", "£2.4bn", 2.4e9, 1e9, Money, "£"},
		{"English money m", "a £5m budget", "£5m", 5e6, 1e6, Money, "£"},
		{"metres, not millions", "a 5 m cable", "5 m", 5, 0, Plain, "m"},
		{"English k", "$3k a year", "$3k", 3000, 1000, Money, "$"},
		{"kWh is not k", "uses 3 kWh", "3 kWh", 3, 0, Plain, "kWh"},
		{"German", "rund 1,2 Mio. € im Jahr", "1,2 Mio. €", 1.2e6, 1e6, Money, "€"},
		{"French", "2,5 milliards d'euros", "2,5 milliards", 2.5e9, 1e9, Plain, ""},
		{"Spanish", "3 mil millones", "3 mil millones", 3e9, 1e9, Plain, ""},
		{"Spanish thousand", "unos 5 mil hogares", "5 mil", 5000, 1000, Plain, ""},
		{"Portuguese", "1,5 milhões", "1,5 milhões", 1.5e6, 1e6, Plain, ""},
		{"Russian", "около 3,5 млн рублей", "3,5 млн рублей", 3.5e6, 1e6, Money, "₽"},
		{"Polish", "2 mld zł", "2 mld zł", 2e9, 1e9, Money, "zł"},
		{"Indonesian", "Rp 15 juta", "Rp 15 juta", 15e6, 1e6, Money, "Rp"},
		{"Filipino", "₱2 milyon", "₱2 milyon", 2e6, 1e6, Money, "₱"},
		{"Turkish", "5 milyar", "5 milyar", 5e9, 1e9, Plain, ""},
		{"Vietnamese", "3 triệu đồng", "3 triệu đồng", 3e6, 1e6, Money, "₫"},
		{"Indian English", "₹2.5 lakh", "₹2.5 lakh", 2.5e5, 1e5, Money, "₹"},
		{"Hindi", "₹3 करोड़", "₹3 करोड़", 3e7, 1e7, Money, "₹"},
		{"Bengali", "৫ লাখ টাকা", "৫ লাখ টাকা", 5e5, 1e5, Money, "৳"},
		{"Arabic", "٣ مليون", "٣ مليون", 3e6, 1e6, Plain, ""},
		{"Persian", "۲ میلیارد", "۲ میلیارد", 2e9, 1e9, Plain, ""},
		{"Hebrew", "4 מיליון", "4 מיליון", 4e6, 1e6, Plain, ""},
		{"Thai", "5 ล้านบาท", "5 ล้านบาท", 5e6, 1e6, Money, "฿"},
		{"Korean", "약 3.5만 원", "3.5만 원", 35000, 1e4, Money, "₩"},
		{"Korean compound", "1만 2천원입니다", "1만 2천원", 12000, 1e3, Money, "₩"},
		{"Korean small × large", "3천만 원", "3천만 원", 3e7, 1e7, Money, "₩"},
		{"Korean in parts", "3억 5000만", "3억 5000만", 3.5e8, 1e4, Plain, ""},
		{"Chinese", "约2亿元", "2亿元", 2e8, 1e8, Money, "CN¥"},
		{"Japanese", "1億2000万円", "1億2000万円", 1.2e8, 1e4, Money, "¥"},
		{"Japanese thousand", "3千円", "3千円", 3000, 1000, Money, "¥"},
	}
	for _, c := range cases {
		ns := Extract(c.text)
		if len(ns) == 0 {
			t.Errorf("%s: no number in %q", c.lang, c.text)
			continue
		}
		n := ns[0]
		if n.Text != c.want || n.Value != c.value || n.Scale != c.scale || n.Kind != c.kind || n.Unit != c.unit {
			t.Errorf("%s: got %q = %v ×%v (%s %q), want %q = %v ×%v (%s %q)", c.lang, n.Text, n.Value, n.Scale, n.Kind, n.Unit, c.want, c.value, c.scale, c.kind, c.unit)
		}
	}
}

func TestScaleParts(t *testing.T) {
	// "1만 2명": ten thousand, and two people; the 2 has no unit or currency, so it stays apart.
	if ns := Extract("1만 2명"); len(ns) != 2 {
		t.Errorf("1만 2명: got %d numbers, want 2", len(ns))
	}
}

func TestScaleRounding(t *testing.T) {
	src := []Source{{Name: "t", Data: map[string]any{"cost_krw": 35123.0, "homes": 1523000.0}}}
	for answer, want := range map[string]Status{
		"3.5만 원":            Found, // 35123 is 3.5만 to one decimal
		"3.6만 원":            Near,
		"about 1.5 million": Found,
		"1.6 million":       NotFound,
	} {
		if m := Check(answer, src); len(m) != 1 || m[0].Status != want {
			t.Errorf("%s: got %v, want %s", answer, m, want)
		}
	}
}
