package numcheck

import "testing"

func TestNumeralValue(t *testing.T) {
	for run, want := range map[string]float64{
		"四十一": 41, "十二": 12, "一百二十": 120, "一百零五": 105, "两千": 2000, "三千五百万": 35e6,
		"三亿五千万": 3.5e8, "一万亿": 1e12, "二〇二四": 2024, "壹佰贰拾": 120, "十": 10, "九十九": 99,
	} {
		if got := numeralValue(run); got != want {
			t.Errorf("%s: got %v, want %v", run, got, want)
		}
	}
}

func TestNumerals(t *testing.T) {
	cases := []struct {
		lang, text string
		want       []string // the numbers found, as written
		values     []float64
	}{
		{"Chinese percent", "约四十一%在晚上", []string{"四十一%"}, []float64{41}},
		{"Chinese money", "每年一百二十元", []string{"一百二十元"}, []float64{120}},
		{"Chinese large", "三千五百万元", []string{"三千五百万元"}, []float64{35e6}},
		{"Chinese decimal", "三点五小时", []string{"三点五"}, []float64{3.5}},
		{"Japanese money", "年間百二十円", []string{"百二十円"}, []float64{120}},
		{"Japanese million", "百万円", []string{"百万円"}, []float64{1e6}},
		{"Chinese kWh", "约三点五千瓦时", []string{"三点五千瓦时"}, []float64{3.5}},
		{"Russian kWh", "около 3,5 кВт·ч", []string{"3,5 кВт·ч"}, []float64{3.5}},
		{"Japanese with digit", "年間一万二千円", []string{"一万二千円"}, []float64{12000}},
		{"single numeral before 倍", "三倍", []string{"三倍"}, []float64{3}}, // a multiple (fractions.go)
		{"year in numerals", "二〇二四年", []string{"二〇二四"}, []float64{2024}},
		// Ordinary words that hold numeral characters stay words.
		{"together", "我们一起去", []string{}, nil},
		{"usually", "一般来说", []string{}, nil},
		{"very", "十分重要", []string{}, nil},
		{"by all means", "千万不要", []string{}, nil},
		{"in case", "万一下雨", []string{}, nil},
		{"one by one", "一一检查", []string{}, nil},
		{"first, an ordinal", "第一次", []string{}, nil},
		{"twentieth, an ordinal", "第二十次", []string{}, nil},
	}
	for _, c := range cases {
		ns := Extract(c.text)
		if len(ns) != len(c.want) {
			t.Errorf("%s: %q gave %d numbers %+v, want %v", c.lang, c.text, len(ns), ns, c.want)
			continue
		}
		for i, n := range ns {
			if n.Text != c.want[i] || n.Value != c.values[i] {
				t.Errorf("%s: got %q = %v, want %q = %v", c.lang, n.Text, n.Value, c.want[i], c.values[i])
			}
		}
	}
}
