package numcheck

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Part of step 1: Chinese and Japanese numerals, rewritten as digits before numbers are found.
//
// 四十一 is 41, 一百二十 is 120, 三千五百万 is 35000000, 二〇二四 is 2024, 三点五 is 3.5. The rest
// of step 1 then reads them like any digits: 四十一% is 41%, 百分之四十一 becomes 100分之41, which
// fractions.go reads as 41%.
//
// The characters also appear inside ordinary words, so only these are rewritten:
//   - a run of two or more numeral characters: 四十一, 一百, 二〇二四;
//   - a single numeral just before a percent sign, a currency (元 円 块), 倍 (times), 割 or 成
//     (tenths) or 時 / 时 (o'clock): 三倍, 五割, 三時; or on either side of 分之 / 分の (parts):
//     三分之一 is one third;
//   - 百 only as the start of 百分之 (per hundred, a percentage).
//
// Never rewritten: a run after 第 (an ordinal: 第一 is "first"), and the words 十分 ("very"),
// 千万 ("by all means"), 万一 ("in case") and 一一 ("one by one"), which no rule above reaches.

// numeralDigits are the numerals for 0-9, including the formal forms used on cheques and banknotes.
var numeralDigits = map[rune]int{
	'〇': 0, '零': 0, '一': 1, '壱': 1, '壹': 1, '二': 2, '弐': 2, '贰': 2, '貳': 2, '两': 2, '兩': 2,
	'三': 3, '参': 3, '叁': 3, '參': 3, '四': 4, '肆': 4, '五': 5, '伍': 5, '六': 6, '陆': 6, '陸': 6,
	'七': 7, '柒': 7, '八': 8, '捌': 8, '九': 9, '玖': 9,
}

// numeralUnits multiply what comes before them. 十 百 千 count within a group of four digits;
// 万 亿 兆 count groups (smallUnits and largeUnits in scale.go hold the same characters).
var numeralUnits = map[rune]float64{
	'十': 10, '拾': 10, '百': 100, '佰': 100, '千': 1e3, '仟': 1e3,
	'万': 1e4, '萬': 1e4, '亿': 1e8, '億': 1e8, '兆': 1e12,
}

// singleNumeralBefore are what may follow a lone numeral for it to count: 三倍, 五割, 三時, 五%.
var singleNumeralBefore = []string{"%", "％", "元", "円", "块", "倍", "割", "成", "時", "时", "分之", "分の"}

// singleNumeralAfter are what may come before a lone numeral for it to count: the 一 of 三分之一.
var singleNumeralAfter = []string{"分之", "分の"}

func isNumeral(r rune) bool {
	_, d := numeralDigits[r]
	_, u := numeralUnits[r]
	return d || u
}

// numeralAt reads a Chinese or Japanese number starting at text[i:]. It returns the number as ASCII
// digits and how many bytes it used, or n == 0 when nothing at i should be rewritten.
func numeralAt(text string, i int) (digits string, n int) {
	r, _ := utf8.DecodeRuneInString(text[i:])
	switch {
	case strings.HasPrefix(text[i:], "百分之"):
		return "100", len("百")
	case isDigitNumeral(r), r == '十', r == '拾': // 十二 (twelve) starts with a unit
	case (r == '百' || r == '千') && startsHundreds(text[i:]): // 百二十 (120), 百万円 (a million yen)
	default:
		return "", 0 // 万 亿 ... don't start a number, nor 千 alone: 千万 is "by all means", 万一 "in case"
	}
	before, _ := utf8.DecodeLastRuneInString(text[:i])
	if before == '第' || unicode.IsDigit(before) {
		return "", 0 // 第一 is "first"; in 3千 the 千 is a unit of the 3 (scale.go)
	}

	// Read the run: numerals, and a decimal part after 点 / 點 when digits follow it.
	end := i
	runes := 0 // numerals in the run, not counting a decimal part
	for end < len(text) {
		c, size := utf8.DecodeRuneInString(text[end:])
		if !isNumeral(c) {
			break
		}
		end += size
		runes++
	}
	runEnd := end
	frac := ""
	if p, size := utf8.DecodeRuneInString(text[end:]); end < len(text) && (p == '点' || p == '點') {
		j := end + size
		for j < len(text) {
			c, size := utf8.DecodeRuneInString(text[j:])
			d, ok := numeralDigits[c]
			if !ok {
				break
			}
			frac += strconv.Itoa(d)
			j += size
		}
		if frac != "" {
			end = j
		}
	}

	if text[i:runEnd] == "一一" {
		return "", 0
	}
	if runes == 1 && frac == "" && !followedBy(text[end:], singleNumeralBefore) && !precededBy(text[:i], singleNumeralAfter) {
		return "", 0
	}
	out := strconv.FormatFloat(numeralValue(text[i:runEnd]), 'f', -1, 64)
	if frac != "" {
		out += "." + frac
	}
	return out, end - i
}

// startsHundreds reports whether a run starting with 百 or 千 is a number: a numeral digit comes
// next (百二十, 千五百), or the run ends in a currency or percent sign (百万円, 千万元).
func startsHundreds(s string) bool {
	_, size := utf8.DecodeRuneInString(s)
	next, _ := utf8.DecodeRuneInString(s[size:])
	if isDigitNumeral(next) {
		return true
	}
	end := 0
	for end < len(s) {
		c, size := utf8.DecodeRuneInString(s[end:])
		if !isNumeral(c) {
			break
		}
		end += size
	}
	return followedBy(s[end:], []string{"%", "％", "元", "円", "块"})
}

func isDigitNumeral(r rune) bool { _, ok := numeralDigits[r]; return ok }

func precededBy(s string, words []string) bool {
	for _, w := range words {
		if strings.HasSuffix(s, w) {
			return true
		}
	}
	return false
}

func followedBy(s string, words []string) bool {
	for _, w := range words {
		if strings.HasPrefix(s, w) {
			return true
		}
	}
	return false
}

// numeralValue adds up a run of numerals. Digits before a unit multiply it (三千 is 3000); a unit
// with no digit before it counts once (十二 is 12); a large unit (万 亿 兆) multiplies everything
// before it unless a larger one came first (三亿五千万 is 3亿 + 5000万). Digits in a row without
// units are positional: 二〇二四 is 2024, and 一百零五 is 105 (零 holds a place).
func numeralValue(run string) float64 {
	var total, section, num float64
	largest := 0.0
	lastDigit := false
	for _, r := range run {
		if d, ok := numeralDigits[r]; ok {
			if lastDigit {
				num = num*10 + float64(d)
			} else {
				num = float64(d)
			}
			lastDigit = true
			continue
		}
		lastDigit = false
		u := numeralUnits[r]
		if u < 1e4 { // 十 百 千
			if num == 0 {
				num = 1
			}
			section += num * u
			num = 0
			continue
		}
		section += num // 万 亿 兆
		if u < largest {
			total += section * u
		} else {
			total = (total + section) * u
			largest = u
		}
		section, num = 0, 0
	}
	return total + section + num
}
