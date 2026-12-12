// Part of step 1: fractions and multiples, in words or digits. Port of fractions.go.
//
// Fractions are read as percentages, and as approximate ones: "a third" is 33%, "half of" is 50%,
// "3分の1" (Japanese), "3分之1" (Chinese) and "3분의 1" (Korean) are one third. Chinese 百分之四十一
// arrives here as 100分之41 (numerals.ts) and is 41%. 割 and 成 count tenths: 3割 is 30%.
//
// Multiples have their own kind, "multiple": "twice as much", "3 times more", "2倍", "2배", "3x".
// Step 4 compares them with ratios in the source, and step 6 with one source value divided by
// another (derive.ts). "3 times a week" is a count, not a multiple, so where a language uses one
// word for both, a comparison word must follow ("as", "more", "plus", "más", "больше" ...).

import type { Kind, Num } from "./extract.ts"
import { newNum } from "./extract.ts"
import { charAt, isLetter, isUnspaced, lastChar, round } from "./text.ts"
import { alternation, contains, wordsBefore } from "./words.ts"

/** Fractions written in words, and the percentage each stands for. A phrase must start a word
 * ("half" is not the end of "behalf"). */
const fractionWords: Record<string, number> = {
  // English: "third" and "quarter" need "a" or "one" ("the third time", "the first quarter")
  "half of": 50, "half the": 50, "a half": 50, "one half": 50, "a third": 100 / 3, "one third": 100 / 3,
  "two thirds": 200 / 3, "a quarter": 25, "one quarter": 25, "three quarters": 75, "a fifth": 20, "a tenth": 10,
  "die Hälfte": 50, "ein Drittel": 100 / 3, "zwei Drittel": 200 / 3, "ein Viertel": 25, "drei Viertel": 75, // German
  "la moitié": 50, "un tiers": 100 / 3, "deux tiers": 200 / 3, "trois quarts": 75, // French
  "la mitad": 50, "un tercio": 100 / 3, "dos tercios": 200 / 3, "una cuarta parte": 25, "tres cuartas partes": 75, // Spanish
  "metade": 50, "um terço": 100 / 3, "dois terços": 200 / 3, // Portuguese
  "la metà": 50, "un terzo": 100 / 3, "due terzi": 200 / 3, "tre quarti": 75, // Italian
  "de helft": 50, "een derde": 100 / 3, "twee derde": 200 / 3, "een kwart": 25, // Dutch
  "половина": 50, "половину": 50, "треть": 100 / 3, "две трети": 200 / 3, "четверть": 25, "три четверти": 75, // Russian
  "połowa": 50, "jedna trzecia": 100 / 3, // Polish
  "yarısı": 50, "üçte biri": 100 / 3, // Turkish
  "setengah": 50, "sepertiga": 100 / 3, "seperempat": 25, // Indonesian, Malay
  "kalahati": 50, // Filipino
  "một nửa": 50, "một phần ba": 100 / 3, // Vietnamese
  "نصف": 50, "ثلث": 100 / 3, "ربع": 25, // Arabic
  "आधा": 50, "आधे": 50, "एक तिहाई": 100 / 3, // Hindi
  "절반": 50, "半分": 50, "半数": 50, "一半": 50, // Korean, Japanese, Chinese
}

/** Multiples written in words, and how many times each means. */
const multipleWords: Record<string, number> = {
  "twice": 2, "double": 2, "triple": 3, // English: a comparison word must follow (comparisons)
  "doppelt so": 2, "dreimal so": 3, "le double": 2, "el doble": 2, "o dobro": 2, "il doppio": 2,
  "вдвое": 2, "втрое": 3, "dua kali lipat": 2, "두 배": 2, "세 배": 3,
}

/** The multiple words that also count events ("twice a week"). */
const needsComparison = new Set(["twice", "double", "triple"])

/** Words that follow a number to make it a multiple, when a comparison word follows them:
 * "3 times more", "3 fois plus", "3 veces más", "в 3 раза больше". */
export const timesWords = ["times", "fois", "veces", "vezes", "volte", "keer", "kez", "kali", "lần", "раза", "раз", "mal"]

/** The words that make "twice" or "3 times" a multiple rather than a count. */
const comparisons = [
  "as", "more", "less", "higher", "lower", "larger", "bigger", "smaller", "greater", "longer", "the", "that",
  "what", "than", "mehr", "weniger", "so", "höher", "plus", "moins", "más", "menos", "mais", "più", "meno",
  "meer", "minder", "больше", "меньше", "дороже", "дешевле", "daha", "lebih", "hơn",
]

const keys = (m: Record<string, number>): string[] => Object.keys(m).sort()

const fractionRe = new RegExp(wordsBefore(keys(fractionWords)), "gu")
const multipleRe = new RegExp(wordsBefore(keys(multipleWords)), "gu")
const comparisonRe = new RegExp("^[ \\u{00A0}]*" + alternation(comparisons), "u")
/** "3分の1" (Japanese), "3分之1" (Chinese), "3분의 1" (Korean): one part of three. */
const partsOfRe = /(\d+)[ \u{00A0}]*(?:分の|分之|분의)[ \u{00A0}]*(\d+)/gu

/** A phrase's value in a table, case ignored: "Die Hälfte" is "die Hälfte". */
function lookup(table: Record<string, number>, phrase: string): number {
  const lower = phrase.toLowerCase()
  for (const [k, v] of Object.entries(table)) if (k.toLowerCase() === lower) return v
  return 0
}

/** The fractions and multiples written in words in text, and fractions written as parts ("3分の1").
 * Each is a number whose words field says it was written in words. */
export function wordNumbers(text: string): Num[] {
  const out: Num[] = []
  const add = (start: number, end: number, kind: Kind, value: number) =>
    out.push(newNum(text, start, end, { kind, value, approx: true, words: true }))
  for (const m of text.matchAll(fractionRe)) {
    const [start, end] = phraseBounds(text, m.index, m.index + m[0].length, fractionWords)
    if (phraseEnds(text, start, end)) add(start, end, "percent", round(lookup(fractionWords, text.slice(start, end))))
  }
  for (const m of text.matchAll(multipleRe)) {
    const [start, end] = phraseBounds(text, m.index, m.index + m[0].length, multipleWords)
    if (!phraseEnds(text, start, end)) continue
    const word = text.slice(start, end).toLowerCase()
    if (needsComparison.has(word) && !comparisonRe.test(text.slice(end))) continue // "twice a week": a count
    add(start, end, "multiple", lookup(multipleWords, word))
  }
  for (const m of text.matchAll(partsOfRe)) {
    const whole = Number(m[1])
    const part = Number(m[2])
    if (whole > 0 && part <= whole) {
      // 100分之41 is exactly 41%; other parts are approximate, rounded like "a third" (33%).
      out.push(newNum(text, m.index, m.index + m[0].length,
        { kind: "percent", value: round((part / whole) * 100), approx: whole !== 100, words: true }))
    }
  }
  return out
}

/** Trims a match of fractionRe or multipleRe to the phrase itself: the patterns also take the
 * character before it, to check the phrase starts a word. */
function phraseBounds(text: string, mStart: number, mEnd: number, phrases: Record<string, number>): [number, number] {
  const lower = text.slice(mStart, mEnd).toLowerCase()
  let start = 0, end = 0
  for (const p of keys(phrases)) {
    const i = lower.indexOf(p.toLowerCase())
    if (i >= 0 && p.length > end - start) {
      start = mStart + i
      end = mStart + i + p.length
    }
  }
  return [start, end]
}

/** Whether a phrase found at text[start:end] ends there: in a spaced script the next character must
 * not be a letter ("halfway" is not "half"); in Korean, Japanese and Chinese a particle may follow
 * at once ("절반이", "半分が"). */
function phraseEnds(text: string, start: number, end: number): boolean {
  if (isUnspaced(lastChar(text.slice(start, end)))) return true
  return end === text.length || !isLetter(charAt(text, end))
}

/** Drops the numbers inside a fraction or multiple found in words or parts: the 3 and the 1 of
 * "3分の1" are part of one third, not numbers of their own. */
export function withoutOverlaps(ns: Num[], words: Num[]): Num[] {
  const out = ns.filter((n) => !words.some((w) => n.start < w.end && n.end > w.start))
  return [...out, ...words]
}

/** Reads a multiple or tenths unit after a number: 倍 배 x × -fach make a multiple; a times word
 * makes one only when a comparison word follows ("3 times more", not "3 times a week"); 割 and 成
 * count tenths, so 3割 is 30%. Returns false when unit is none of these. */
export function timesUnit(n: Num, unit: string, after: string): boolean {
  if (unit === "倍" || unit === "배" || unit === "x" || unit === "×" || unit.endsWith("fach")) {
    n.kind = "multiple"
  } else if (unit === "割" || unit === "成") {
    n.kind = "percent"
    n.value *= 10
    if (n.other) n.other.value *= 10
  } else if (contains(timesWords, unit)) {
    if (comparisonRe.test(after)) n.kind = "multiple"
  } else {
    return false
  }
  return true
}
