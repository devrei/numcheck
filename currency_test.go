package numcheck

import "testing"

func TestCurrencies(t *testing.T) {
	cases := []struct{ text, want, unit string }{
		{"€ 12,50", "€ 12,50", "€"},
		{"12,50 €", "12,50 €", "€"},
		{"US$ 20", "US$ 20", "$"},
		{"20 dollars", "20 dollars", "$"},
		{"R$ 30", "R$ 30", "R$"},
		{"HK$40", "HK$40", "HK$"},
		{"1 500 ₽ в месяц", "1 500 ₽", "₽"},
		{"1500 руб. в месяц", "1500 руб.", "₽"},
		{"200 грн", "200 грн", "₴"},
		{"49,99 zł", "49,99 zł", "zł"},
		{"299 Kč", "299 Kč", "Kč"},
		{"99 kr", "99 kr", "kr"},
		{"5 000 Ft", "5 000 Ft", "Ft"},
		{"50 lei", "50 lei", "lei"},
		{"₺120", "₺120", "₺"},
		{"50.000 đ", "50.000 đ", "₫"},
		{"฿350", "฿350", "฿"},
		{"₪45", "₪45", "₪"},
		{"₦5,000", "₦5,000", "₦"},
		{"Rp15.000", "Rp15.000", "Rp"},
		{"RM 20", "RM 20", "RM"},
		{"CHF 15", "CHF 15", "CHF"},
		{"SAR 100", "SAR 100", "SAR"},
		{"৳500", "৳500", "৳"},
		{"₹1,200", "₹1,200", "₹"},
		{"PLN 40", "PLN 40", "zł"},
		{"40 SEK", "40 SEK", "kr"},
	}
	for _, c := range cases {
		ns := Extract(c.text)
		if len(ns) == 0 || ns[0].Text != c.want || ns[0].Kind != Money || ns[0].Unit != c.unit {
			t.Errorf("%q: got %+v, want %q in %s", c.text, ns, c.want, c.unit)
		}
	}
	// Case matters: twenty feet are not twenty forints.
	if ns := Extract("a 20 ft hose"); len(ns) != 1 || ns[0].Kind == Money {
		t.Errorf("20 ft: got %+v", ns)
	}
}
