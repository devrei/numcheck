// Part of step 1: large-number words and units after a number: "1.5 million", "£2bn", "3 lakh",
// "1,2 Mio.", "3.5만", "2億円", "1만 2천원". Port of scale.go.
//
// The number's value is the whole amount (3.5만 is 35000) and scale is the multiplier written
// (10000), so step 4 can round the way the answer does: "3.5만" stands for anything from 34500 to
// 35499, just as "1.5 million" stands for anything from 1450000 to 1549999.
//
// Chinese, Japanese and Korean build numbers from units: a small unit (十 百 千, 십 백 천) times a
// large one (万 亿 兆, 만 억 조), so 千万 / 천만 is ten million. A number may also be written in
// parts, largest first: "1만 2천원" is 12000 won, "3억 5000만" is 350 million. mergeUnitParts adds
// such parts into one number.

import type { Num } from "./extract.ts"
import { endsLatin, quoteWord } from "./text.ts"

/** The large-number words of many languages, by the amount they stand for. Each is matched after
 * a number, with or without a space; case is ignored. */
const scaleWords: [number, string[]][] = [
  [1e3, ["thousand", "k", "tausend", "tsd.", "mille", "mil", "duizend", "tusen", "tuhat", "ezer", "tisíc",
    "tys.", "тыс.", "тысяча", "тысячи", "тысяч", "хиляди", "χιλ.", "ribu", "libo", "bin", "nghìn", "ngàn",
    "हज़ार", "हजार", "হাজার", "ألف", "هزار", "אלף", "พัน"]],
  [1e4, ["หมื่น"]],
  [1e5, ["lakh", "lakhs", "lac", "लाख", "লাখ", "লক্ষ", "แสน"]],
  [1e6, ["million", "millions", "mn", "mio.", "millionen", "millón", "millones", "milhão", "milhões",
    "milione", "milioni", "miljoen", "miljon", "miljoner", "miljoonaa", "millió", "milion", "miliony",
    "milionów", "mln", "млн", "миллион", "миллиона", "миллионов", "εκατ.", "juta", "milyon", "triệu",
    "مليون", "ملايين", "میلیون", "מיליון", "ล้าน"]],
  [1e7, ["crore", "crores", "करोड़", "करोड", "কোটি"]],
  [1e9, ["billion", "billions", "bn", "mrd.", "milliarde", "milliarden", "milliard", "milliards",
    "mil millones", "bilhão", "bilhões", "miliardo", "miliardi", "miljard", "miljarder", "miliard",
    "miliardy", "miliardów", "mld", "млрд", "миллиард", "миллиарда", "миллиардов", "δισ.", "miliar",
    "milyar", "bilyon", "tỷ", "مليار", "میلیارد", "מיליארד"]],
  [1e12, ["trillion", "trillions"]],
]

/** Scale words that mean something else after a bare number: "5 m" is five metres, but "£5m" is
 * five million pounds. They count only after a currency. */
const moneyOnlyScales: Record<string, number> = { m: 1e6 }

/** The Chinese, Japanese and Korean units: a small unit, a large one, or a small unit times a large. */
const smallUnits: Record<string, number> = { 十: 10, 拾: 10, 百: 100, 佰: 100, 千: 1e3, 仟: 1e3, 십: 10, 백: 100, 천: 1e3 }
const largeUnits: Record<string, number> = { 万: 1e4, 萬: 1e4, 亿: 1e8, 億: 1e8, 兆: 1e12, 만: 1e4, 억: 1e8, 조: 1e12 }

const cjkUnits = "[十拾百佰千仟십백천]?[万萬亿億兆만억조]|[百佰千仟백천]"

/** The regular expression for any scale word, longest first so "millionen" wins over "million".
 * Words ending in a Latin letter must end there ("mil" is not the start of "miles"). */
export const scalePattern = (() => {
  const words = [...scaleWords.flatMap(([, ws]) => ws), ...Object.keys(moneyOnlyScales)]
  words.sort((a, b) => b.length - a.length)
  const alts = words.map((w) => quoteWord(w, true) + (endsLatin(w) ? "\\b" : ""))
  return "(?:" + alts.join("|") + ")|" + cjkUnits
})()

const scaleFactor = new Map(scaleWords.flatMap(([f, ws]) => ws.map((w) => [w.toLowerCase(), f] as const)))

/** The amount a scale word stands for, and whether it is a Chinese, Japanese or Korean unit (which
 * may be followed by smaller parts, see mergeUnitParts). factor is 0 for no scale word. */
export function scaleOf(word: string, money: boolean): { factor: number; cjk: boolean } {
  word = word.replaceAll("\u00a0", " ").trim()
  if (word === "") return { factor: 0, cjk: false }
  const lower = word.toLowerCase()
  if (lower in moneyOnlyScales) return { factor: money ? moneyOnlyScales[lower] : 0, cjk: false }
  const f = scaleFactor.get(lower)
  if (f !== undefined) return { factor: f, cjk: false }
  let factor = 1
  for (const c of word) factor *= smallUnits[c] ?? largeUnits[c] ?? 1
  return { factor, cjk: true }
}

/** Joins a number written in parts with Chinese, Japanese or Korean units, largest first ("1만 2천원",
 * "3억 5000만"), into one number. ns must be in text order. */
export function mergeUnitParts(text: string, ns: Num[]): Num[] {
  const out: Num[] = []
  for (const n of ns) {
    const a = out[out.length - 1]
    if (a) {
      const between = text.slice(a.end, n.start)
      // The next part joins when it is smaller, follows directly or after one space, and is
      // clearly part of the amount: it has a unit of its own ("2천") or a currency ("2345원").
      // "1만 2명" (10000, and 2 people) stays two numbers.
      const part = n.cjkUnit || n.kind === "money"
      if (a.cjkUnit && a.kind === "plain" && a.unit === "" && part && (between === "" || between === " ") &&
        n.scale < a.scale && n.value < a.scale) {
        a.value += n.value
        a.end = n.end
        a.text = text.slice(a.start, a.end)
        a.scale = n.scale
        a.decimals = n.decimals
        a.cjkUnit = n.cjkUnit
        a.kind = n.kind
        a.unit = n.unit
        continue
      }
    }
    out.push(n)
  }
  return out
}
