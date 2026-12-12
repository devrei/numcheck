// Part of step 1: signs. A number may be written negative, "-5%", "−£12" or "minus 3 kWh", or
// with a plus, "+5%". Its value then carries the sign, and signed records that the answer wrote
// one (step 4 uses this: convert.ts, signedCandidates). Port of sign.go.
//
// The same marks join numbers, so a sign counts only where nothing it could join comes before it:
//   - "4-7 p.m." and "4 – 7" are ranges, and "10 − 3" or "10 minus 3" are sums: a digit (or a
//     percent sign) comes before the mark, so the 7 and the 3 are not negative;
//   - "COVID-19" and "A-5" are names: a letter touches the mark (except in Korean, Chinese and
//     Japanese, where words touch numbers: 変化は－５％);
//   - "costs – 5 pounds" is a dash in a sentence: a sign must touch its number.

import { currencyBefore, currencyBeforePattern } from "./currency.ts"
import type { Num } from "./extract.ts"
import { charAt, charBefore, isDigit, isLetter, isUnspaced, lastChar } from "./text.ts"
import { alternation, tail, wordsBefore } from "./words.ts"

/** The characters written as a sign before a number, and whether each is negative. The en dash
 * stands in for a minus in much typeset text, and the no-break hyphen where a writer keeps the sign
 * on its number's line; full-width forms come from Chinese and Japanese. */
const signMarks: Record<string, boolean> = {
  "-": true, "−": true, "–": true, "‑": true, "－": true, // hyphen-minus, U+2212 minus, U+2013 en dash, U+2011 no-break hyphen, full-width
  "+": false, "＋": false,
}

/** Words before a number that make it negative: "minus 5", "минус 5", "마이너스 5", "マイナス5",
 * Chinese 负5 and 零下5 ("below zero"). French moins, Spanish menos and Italian meno are left out:
 * before a number they mostly mean "at least" (au moins 5, al menos 5) or "more or less" (più o meno). */
const minusWords = [
  "minus", "negative", "минус", "мінус", "eksi", "âm", "negatif",
  "마이너스", "マイナス", "负", "負", "零下",
]

/** A minus word that stands on its own just before a number. */
const minusBeforeRe = new RegExp(wordsBefore(minusWords) + "[ \\u{00A0}]*$", "u")
/** Finds just the word, without the character before it. */
const minusWordRe = new RegExp(alternation(minusWords) + "[ \\u{00A0}]*$", "u")
/** A currency written before the sign, "£-12", standing on its own. */
const currencyBeforeSignRe = new RegExp("(?:^|[^\\p{L}])(" + currencyBeforePattern + ")[ \\u{00A0}\\u{202F}]?$", "du")

/** Gives each number the sign written before it, if any, widening the number to take it in. Dates
 * and clock times have no sign. */
export function withSigns(text: string, ns: Num[]): Num[] {
  for (const n of ns) {
    if (n.kind === "date" || n.kind === "time") continue
    const sign = signBefore(text, n.start)
    if (!sign) continue
    n.signed = true
    if (sign.negative) {
      n.value = -n.value
      if (n.other) n.other.value = -n.other.value
    }
    n.start = sign.start
    n.text = text.slice(sign.start, n.end)
    if (n.kind === "plain" && !n.unit) { // "£-12": the currency comes before the sign
      const { lead, offset } = tail(text, n.start)
      const m = currencyBeforeSignRe.exec(lead)
      if (m) {
        const [at] = m.indices![1]!
        n.kind = "money"
        n.unit = currencyBefore[m[1]!]!
        n.start = offset + at
        n.text = text.slice(n.start, n.end)
      }
    }
  }
  return ns
}

/** A sign written just before text[at]: a mark touching the number, or a minus word. */
function signBefore(text: string, at: number): { start: number; negative: boolean } | undefined {
  const before = text.slice(0, at)
  const c = lastChar(before)
  if (c in signMarks) {
    const start = at - c.length
    const prev = charBefore(text, start)
    const name = isLetter(prev) && !isUnspaced(prev) // Japanese 変化は－５％ is a sign
    if (start > 0 && (name || isDigit(prev))) return undefined // "COVID-19", "4-7"
    if (joinsNumbers(text.slice(0, start))) return undefined // "4 – 7", "10 - 3"
    return { start, negative: signMarks[c] }
  }
  const { lead, offset } = tail(text, at)
  if (minusBeforeRe.test(lead)) {
    const m = minusWordRe.exec(lead)
    if (m && !joinsNumbers(text.slice(0, offset + m.index))) return { start: offset + m.index, negative: true }
  }
  return undefined
}

/** Marks money written alone in round brackets, "(£12)", as accounts write a loss. Prose brackets
 * amounts too, "the fee (£12) is due", so the number stays positive: brackets only lets it match a
 * negative value without the doubt that its sign was left off (convert.ts). */
export function inBrackets(text: string, ns: Num[]): void {
  for (const n of ns) {
    if (n.kind !== "money" || n.signed) continue
    const open = charBefore(text, n.start)
    const shut = charAt(text, n.end)
    n.brackets = (open === "(" && shut === ")") || (open === "（" && shut === "）")
  }
}

/** Whether the text before a sign ends in a number, so the sign is a range dash or a minus between
 * two numbers rather than a sign: "4 – 7", "10 − 3", "41% - 5". */
function joinsNumbers(before: string): boolean {
  const c = lastChar(before.replace(/[ \u00a0\u202f]+$/u, ""))
  return isDigit(c) || c === "%"
}
