// Part of step 1: words around a number that change how it is read, in many languages.
// Port of words.go.
//
//   - Hedges ("about 40%") widen the margin for Near (match.ts). Most languages put them before
//     the number; Korean, Japanese and Chinese also put them after ("40% 정도", "40%ほど").
//   - Percent words ("41 Prozent", "41 процент") make a number a percentage, as "%" does.
//     Turkish puts its word first: "yüzde 41".
//   - Clock words ("16 Uhr", "16時", "16시") make a number an hour of the day, as ":00" does;
//     "오후", "午後", "下午" before a number mean afternoon, as "p.m." does after it.

import { endsLatin, isUnspaced, quoteWord } from "./text.ts"

/** Words just before a number that mean it is approximate. */
export const hedgesBefore = [
  "about", "around", "roughly", "approximately", "nearly", "almost", "some", "~", "≈", // English
  "etwa", "ungefähr", "rund", "ca.", "circa", "knapp", "fast", // German
  "environ", "presque", "près de", "quelque", // French
  "aproximadamente", "alrededor de", "cerca de", "casi", "unos", "unas", // Spanish, Portuguese
  "quase", "uns", "umas", // Portuguese
  "quasi", "intorno a", // Italian
  "ongeveer", "bijna", "zo'n", // Dutch
  "ungefär", "nästan", "cirka", // Swedish
  "około", "prawie", "ok.", // Polish
  "около", "примерно", "почти", "приблизительно", // Russian
  "близько", "приблизно", "майже", // Ukrainian
  "περίπου", "σχεδόν", // Greek
  "yaklaşık", "neredeyse", // Turkish
  "sekitar", "kira-kira", "hampir", // Indonesian, Malay
  "mga", "halos", "humigit-kumulang", // Filipino
  "khoảng", "gần", "xấp xỉ", // Vietnamese
  "حوالي", "نحو", "تقريبا", "تقريبًا", // Arabic
  "حدود", "تقریباً", "تقریبا", // Persian
  "כמעט", // Hebrew
  "लगभग", "करीब", "क़रीब", "तकरीबन", // Hindi
  "প্রায়", // Bengali
  "ประมาณ", "เกือบ", // Thai
  "약", "대략", "거의", // Korean
  "约", "大约", "大概", "将近", "近", // Chinese
  "約", "およそ", "大体", "ほぼ", // Japanese
]

/** Words just after a number that mean it is approximate. */
export const hedgesAfter = [
  "정도", "쯤", "가량", // Korean
  "ほど", "くらい", "ぐらい", "程度", // Japanese
  "左右", "上下", "前后", "前後", // Chinese
  "בערך", // Hebrew
]

/** Words after a number that make it a percentage. */
export const percentWords = [
  "percent", "per cent", "prozent", "pour cent", "pourcent", "por ciento", "por cento", "per cento",
  "procent", "procento", "procenta", "процент", "процента", "процентов", "відсоток",
  "відсотки", "відсотків", "τοις εκατό", "persen", "porsyento", "phần trăm", "في المئة", "بالمئة",
  "درصد", "אחוז", "אחוזים", "प्रतिशत", "শতাংশ", "เปอร์เซ็นต์", "퍼센트", "パーセント",
]

/** Percent words that come before the number: Turkish "yüzde 41". */
export const percentWordsBefore = ["yüzde"]

/** Words after a number that make it an hour of the day: "16 Uhr", "16時", "16시", "16 giờ".
 * 시 and 時 followed by 간 / 間 mean hours of time, not a clock time: "3시간", "3時間". */
export const clockWords = ["uhr", "時", "시", "giờ"]

/** Words before a number meaning p.m.: "오후 4시", "午後4時", "下午4点". */
export const afternoonBefore = ["오후", "午後", "下午", "晚上"]

/** Go's \s: only ASCII white space. */
export const ws = "[\\t\\n\\f\\r ]"

/** A regular expression matching any of words, longest first, case ignored. A word ending in a
 * Latin letter must end there: "uhr" is not the start of "uhrzeit". */
export function alternation(words: string[]): string {
  const sorted = [...words].sort((a, b) => b.length - a.length)
  return "(?:" + sorted.map((w) => quoteWord(w, true) + (endsLatin(w) ? "\\b" : "")).join("|") + ")"
}

/** A regular expression for any of words ending just before a number. A word from a spaced script
 * must start a word ("some" is not the end of "handsome"); one from an unspaced script may touch
 * the letters before it ("大约" ends in "约"). */
export function wordsBefore(words: string[]): string {
  const spaced = words.filter((w) => !isUnspaced([...w][0]))
  const unspaced = words.filter((w) => isUnspaced([...w][0]))
  const alts: string[] = []
  if (spaced.length > 0) alts.push("(?:^|\\P{L})" + alternation(spaced))
  if (unspaced.length > 0) alts.push(alternation(unspaced))
  return "(?:" + alts.join("|") + ")"
}

/** How far before a number its words are looked for: room for the longest hedge, percent,
 * afternoon or minus word ("приблизительно"), the character before it, and spaces. Looking at no
 * more keeps reading a long text linear: a regular expression anchored at the end with $ still
 * scans everything before it. Counted in UTF-16 units, so it reaches at least as far as Go's 64
 * bytes. */
const lookBack = 64

/** The last lookBack units of text before at, cut between characters, and where it starts. */
export function tail(text: string, at: number): { lead: string; offset: number } {
  let start = Math.max(0, at - lookBack)
  const c = text.charCodeAt(start)
  if (start > 0 && c >= 0xdc00 && c <= 0xdfff) start++ // not half of a surrogate pair
  return { lead: text.slice(start, at), offset: start }
}

const hedgeBeforeRe = new RegExp(wordsBefore(hedgesBefore) + ws + "*$", "u")
const hedgeAfterRe = new RegExp("^" + ws + "*" + alternation(hedgesAfter), "u")
export const afternoonBeforeRe = new RegExp(wordsBefore(afternoonBefore) + ws + "*$", "u")
export const percentBeforeRe = new RegExp(wordsBefore(percentWordsBefore) + ws + "+$", "u")
/** Finds just the percent word, without the character before it. */
const percentWordBeforeRe = new RegExp(alternation(percentWordsBefore) + ws + "+$", "u")

/** Whether a hedge word sits just before or just after a number. A percent word before the number
 * may come between: "yaklaşık yüzde 41". */
export function hedged(before: string, after: string): boolean {
  const m = percentWordBeforeRe.exec(before)
  if (m) before = before.slice(0, m.index) // drop "yüzde" and look for a hedge before it
  return hedgeBeforeRe.test(before) || hedgeAfterRe.test(after)
}

/** What a word matched after a number means. */
export const isPercentWord = (w: string): boolean => contains(percentWords, w)
export const isClockWord = (w: string): boolean => contains(clockWords, w)

export function contains(words: string[], w: string): boolean {
  w = w.replaceAll("\u00a0", " ").toLowerCase()
  return words.includes(w)
}

/** Whether a clock word is the start of a word for hours of time ("3시간"). */
export function hoursNotClock(word: string, after: string): boolean {
  return (word === "시" && after.startsWith("간")) || (word === "時" && after.startsWith("間"))
}
