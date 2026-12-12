// Part of step 1: Chinese and Japanese numerals, rewritten as digits before numbers are found.
// Port of numerals.go.
//
// 四十一 is 41, 一百二十 is 120, 三千五百万 is 35000000, 二〇二四 is 2024, 三点五 is 3.5. The rest
// of step 1 then reads them like any digits: 四十一% is 41%, 百分之四十一 becomes 100分之41, which
// fractions.ts reads as 41%.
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
//
// Every numeral character is one UTF-16 unit, so lengths here count characters.

import { charBefore, formatFloat, isDigit } from "./text.ts"

/** The numerals for 0-9, including the formal forms used on cheques and banknotes. */
const numeralDigits: Record<string, number> = {
  〇: 0, 零: 0, 一: 1, 壱: 1, 壹: 1, 二: 2, 弐: 2, 贰: 2, 貳: 2, 两: 2, 兩: 2,
  三: 3, 参: 3, 叁: 3, 參: 3, 四: 4, 肆: 4, 五: 5, 伍: 5, 六: 6, 陆: 6, 陸: 6,
  七: 7, 柒: 7, 八: 8, 捌: 8, 九: 9, 玖: 9,
}

/** Units multiply what comes before them. 十 百 千 count within a group of four digits; 万 亿 兆
 * count groups (smallUnits and largeUnits in scale.ts hold the same characters). */
const numeralUnits: Record<string, number> = {
  十: 10, 拾: 10, 百: 100, 佰: 100, 千: 1e3, 仟: 1e3,
  万: 1e4, 萬: 1e4, 亿: 1e8, 億: 1e8, 兆: 1e12,
}

/** What may follow a lone numeral for it to count: 三倍, 五割, 三時, 五%. */
const singleNumeralBefore = ["%", "％", "元", "円", "块", "倍", "割", "成", "時", "时", "分之", "分の"]

/** What may come before a lone numeral for it to count: the 一 of 三分之一. */
const singleNumeralAfter = ["分之", "分の"]

const isDigitNumeral = (c: string): boolean => c in numeralDigits
const isNumeral = (c: string): boolean => c in numeralDigits || c in numeralUnits

/** Reads a Chinese or Japanese number starting at text[i]. It returns the number as ASCII digits
 * and how many characters it used, or n 0 when nothing at i should be rewritten. */
export function numeralAt(text: string, i: number): { digits: string; n: number } {
  const none = { digits: "", n: 0 }
  const c = text[i]
  if (text.startsWith("百分之", i)) return { digits: "100", n: 1 }
  const starts =
    isDigitNumeral(c) || c === "十" || c === "拾" || // 十二 (twelve) starts with a unit
    ((c === "百" || c === "千") && startsHundreds(text.slice(i))) // 百二十 (120), 百万円 (a million yen)
  if (!starts) return none // 万 亿 ... don't start a number, nor 千 alone: 千万 is "by all means", 万一 "in case"
  const before = charBefore(text, i)
  if (before === "第" || (before !== "" && isDigit(before))) {
    return none // 第一 is "first"; in 3千 the 千 is a unit of the 3 (scale.ts)
  }

  // Read the run: numerals, and a decimal part after 点 / 點 when digits follow it.
  let end = i
  while (end < text.length && isNumeral(text[end])) end++
  const runEnd = end
  const runes = runEnd - i // numerals in the run, not counting a decimal part
  let frac = ""
  if (end < text.length && (text[end] === "点" || text[end] === "點")) {
    let j = end + 1
    while (j < text.length && isDigitNumeral(text[j])) frac += String(numeralDigits[text[j++]])
    if (frac !== "") end = j
  }

  if (text.slice(i, runEnd) === "一一") return none
  if (runes === 1 && frac === "" && !followedBy(text.slice(end), singleNumeralBefore) &&
    !precededBy(text.slice(0, i), singleNumeralAfter)) {
    return none
  }
  let digits = formatFloat(numeralValue(text.slice(i, runEnd)))
  if (frac !== "") digits += "." + frac
  return { digits, n: end - i }
}

/** Whether a run starting with 百 or 千 is a number: a numeral digit comes next (百二十, 千五百),
 * or the run ends in a currency or percent sign (百万円, 千万元). */
function startsHundreds(s: string): boolean {
  if (isDigitNumeral(s[1] ?? "")) return true
  let end = 0
  while (end < s.length && isNumeral(s[end])) end++
  return followedBy(s.slice(end), ["%", "％", "元", "円", "块"])
}

const followedBy = (s: string, words: string[]): boolean => words.some((w) => s.startsWith(w))
const precededBy = (s: string, words: string[]): boolean => words.some((w) => s.endsWith(w))

/** Adds up a run of numerals. Digits before a unit multiply it (三千 is 3000); a unit with no
 * digit before it counts once (十二 is 12); a large unit (万 亿 兆) multiplies everything before it
 * unless a larger one came first (三亿五千万 is 3亿 + 5000万). Digits in a row without units are
 * positional: 二〇二四 is 2024, and 一百零五 is 105 (零 holds a place). */
export function numeralValue(run: string): number {
  let total = 0, section = 0, num = 0, largest = 0
  let lastDigit = false
  for (const c of run) {
    if (c in numeralDigits) {
      num = lastDigit ? num * 10 + numeralDigits[c] : numeralDigits[c]
      lastDigit = true
      continue
    }
    lastDigit = false
    const u = numeralUnits[c]
    if (u < 1e4) { // 十 百 千
      section += (num === 0 ? 1 : num) * u
      num = 0
      continue
    }
    section += num // 万 亿 兆
    if (u < largest) {
      total += section * u
    } else {
      total = (total + section) * u
      largest = u
    }
    section = 0
    num = 0
  }
  return total + section + num
}
