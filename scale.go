package numcheck

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Part of step 1: large-number words and units after a number: "1.5 million", "£2bn", "3 lakh",
// "1,2 Mio.", "3.5만", "2億円", "1만 2천원".
//
// The number's Value is the whole amount (3.5만 is 35000) and Scale is the multiplier written
// (10000), so step 4 can round the way the answer does: "3.5만" stands for anything from 34500 to
// 35499, just as "1.5 million" stands for anything from 1450000 to 1549999.
//
// Chinese, Japanese and Korean build numbers from units: a small unit (十 百 千, 십 백 천) times a
// large one (万 亿 兆, 만 억 조), so 千万 / 천만 is ten million. A number may also be written in
// parts, largest first: "1만 2천원" is 12000 won, "3억 5000만" is 350 million. mergeUnitParts adds
// such parts into one number.

// scaleWords are the large-number words of many languages, by the amount they stand for.
// Each is matched after a number, with or without a space; case is ignored.
var scaleWords = map[float64][]string{
	1e3: {"thousand", "k", "tausend", "tsd.", "mille", "mil", "duizend", "tusen", "tuhat", "ezer", "tisíc",
		"tys.", "тыс.", "тысяча", "тысячи", "тысяч", "хиляди", "χιλ.", "ribu", "libo", "bin", "nghìn", "ngàn",
		"हज़ार", "हजार", "হাজার", "ألف", "هزار", "אלף", "พัน"},
	1e4: {"หมื่น"},
	1e5: {"lakh", "lakhs", "lac", "लाख", "লাখ", "লক্ষ", "แสน"},
	1e6: {"million", "millions", "mn", "mio.", "millionen", "millón", "millones", "milhão", "milhões",
		"milione", "milioni", "miljoen", "miljon", "miljoner", "miljoonaa", "millió", "milion", "miliony",
		"milionów", "mln", "млн", "миллион", "миллиона", "миллионов", "εκατ.", "juta", "milyon", "triệu",
		"مليون", "ملايين", "میلیون", "מיליון", "ล้าน"},
	1e7: {"crore", "crores", "करोड़", "करोड", "কোটি"},
	1e9: {"billion", "billions", "bn", "mrd.", "milliarde", "milliarden", "milliard", "milliards",
		"mil millones", "bilhão", "bilhões", "miliardo", "miliardi", "miljard", "miljarder", "miliard",
		"miliardy", "miliardów", "mld", "млрд", "миллиард", "миллиарда", "миллиардов", "δισ.", "miliar",
		"milyar", "bilyon", "tỷ", "مليار", "میلیارد", "מיליארד"},
	1e12: {"trillion", "trillions"},
}

// moneyOnlyScales are scale words that mean something else after a bare number: "5 m" is five
// metres, but "£5m" is five million pounds. They count only after a currency.
var moneyOnlyScales = map[string]float64{"m": 1e6}

// The Chinese, Japanese and Korean units: a small unit, a large one, or a small unit times a large.
var (
	smallUnits = map[rune]float64{'十': 10, '拾': 10, '百': 100, '佰': 100, '千': 1e3, '仟': 1e3, '십': 10, '백': 100, '천': 1e3}
	largeUnits = map[rune]float64{'万': 1e4, '萬': 1e4, '亿': 1e8, '億': 1e8, '兆': 1e12, '만': 1e4, '억': 1e8, '조': 1e12}
)

const cjkUnits = `[十拾百佰千仟십백천]?[万萬亿億兆만억조]|[百佰千仟백천]`

// scalePattern is the regular expression for any scale word, longest first so "millionen" wins
// over "million". Words ending in a Latin letter must end there ("mil" is not the start of "miles").
var scalePattern = func() string {
	var words []string
	for _, ws := range scaleWords {
		words = append(words, ws...)
	}
	for w := range moneyOnlyScales {
		words = append(words, w)
	}
	sort.Slice(words, func(i, j int) bool { return len(words[i]) > len(words[j]) })
	var alts []string
	for _, w := range words {
		alt := regexp.QuoteMeta(w)
		alt = strings.ReplaceAll(alt, " ", `[ \x{00A0}]`) // "mil millones"
		if last := w[len(w)-1]; last < 128 && unicode.IsLetter(rune(last)) {
			alt += `\b`
		}
		alts = append(alts, alt)
	}
	return `(?i:` + strings.Join(alts, "|") + `)|` + cjkUnits
}()

var scaleFactor = func() map[string]float64 {
	m := map[string]float64{}
	for f, ws := range scaleWords {
		for _, w := range ws {
			m[strings.ToLower(w)] = f
		}
	}
	return m
}()

// scaleOf is the amount a scale word stands for, and whether it is a Chinese, Japanese or Korean
// unit (which may be followed by smaller parts, see mergeUnitParts). It is 0 for no scale word.
func scaleOf(word string, money bool) (factor float64, cjk bool) {
	word = strings.TrimSpace(strings.ReplaceAll(word, "\u00a0", " "))
	if word == "" {
		return 0, false
	}
	if f, ok := moneyOnlyScales[strings.ToLower(word)]; ok {
		if money {
			return f, false
		}
		return 0, false
	}
	if f, ok := scaleFactor[strings.ToLower(word)]; ok {
		return f, false
	}
	f := 1.0
	for _, r := range word {
		switch {
		case smallUnits[r] != 0:
			f *= smallUnits[r]
		case largeUnits[r] != 0:
			f *= largeUnits[r]
		}
	}
	return f, true
}

// mergeUnitParts joins a number written in parts with Chinese, Japanese or Korean units, largest
// first ("1만 2천원", "3억 5000만"), into one number. ns must be in text order.
func mergeUnitParts(text string, ns []Number) []Number {
	var out []Number
	for _, n := range ns {
		if len(out) > 0 {
			a := &out[len(out)-1]
			between := text[a.End:n.Start]
			// The next part joins when it is smaller, follows directly or after one space, and is
			// clearly part of the amount: it has a unit of its own ("2천") or a currency ("2345원").
			// "1만 2명" (10000, and 2 people) stays two numbers.
			part := n.cjkUnit || n.Kind == Money
			if a.cjkUnit && a.Kind == Plain && a.Unit == "" && part && (between == "" || between == " ") && n.Scale < a.Scale && n.Value < a.Scale {
				a.Value += n.Value
				a.End = n.End
				a.Text = text[a.Start:a.End]
				a.Scale, a.Decimals, a.cjkUnit = n.Scale, n.Decimals, n.cjkUnit
				a.Kind, a.Unit = n.Kind, n.Unit
				continue
			}
		}
		out = append(out, n)
	}
	return out
}
