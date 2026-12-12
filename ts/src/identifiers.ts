// Step 1, continued: find identifiers, the numbers that name something rather than count it.
//
// "Order A-1043", "SKU20417" and "ticket #1043" hold digits, but nobody means 1043 of anything.
// Such codes are read whole, as identifiers, and step 4 compares them only with identifiers: the
// same code, with case and separators ignored (match.ts).
//
// A code is an identifier when it has at least MinIDDigits digits and either
//   - starts with a letter and runs on in letters, digits and the separators - _ / ("A-1043",
//     "SKU20417", "RTX4090"); or
//   - follows a number sign: "#1043", "№ 1043", "No. 1043", "Nr. 1043".
//
// Codes with fewer digits ("A4", "MP3", "COVID-19") and versions ("v1.2.3") stay as they were. A
// code that is a number with a currency or unit ("EUR1200") stays a quantity.

import { type Num, newNum } from "./extract.ts"
import { withoutOverlaps } from "./fractions.ts"
import { normalize } from "./normalize.ts"
import { charAt, charBefore, isDigit, trimSpace, wordLetter } from "./text.ts"

/** What a number is for, which decides how it may be compared:
 *  - "" (a quantity) counts or measures something ("3 items", "£42.50") and is compared as a
 *    number: rounding, conversions, near, derived. Left out of JSON.
 *  - "identifier" names something ("A-1043", "#1043", a value under an "order_id" key). It is
 *    compared only with identifiers, as the same code; value is 0 unless a JSON number gave it.
 *  - "either" is a bare whole number inside a JSON string ("Room 101"): it may name or count, so it
 *    is compared both ways. Only source values have it (source.ts).
 *  - "position" marks a point on a scale: a date or a time of day (positions.ts). */
export type Role = "" | "identifier" | "either" | "position" | "count"

/** A code needs at least this many digits to be read as an identifier. */
export const MinIDDigits = 3

/** The code itself: letters and digits, joined by - _ or /. */
const idCode = "[A-Za-z0-9]+(?:[-_/][A-Za-z0-9]+)*"
const letterCodeRe = /[A-Za-z][A-Za-z0-9]*(?:[-_/][A-Za-z0-9]+)*/g // starts with a letter
const signedCodeRe = new RegExp("(?:#|№ ?|\\b(?:No|Nr|no|nr)\\. ?)" + idCode, "g") // after a number sign
const idPrefixRe = /^(?:#|№ ?|(?:No|Nr|no|nr)\. ?)/

/** The identifiers in text (digits already 0-9). Numbers read inside one are dropped from ns; one
 * with a currency, unit or scale word keeps its place instead ("EUR1200"). */
export function identifiers(text: string, ns: Num[]): Num[] {
  const ids: Num[] = []
  const taken = (start: number, end: number) => ids.some((id) => start < id.end && end > id.start)
  for (const re of [signedCodeRe, letterCodeRe]) {
    for (const m of text.matchAll(re)) {
      const start = m.index, end = m.index + m[0].length
      if (digitCount(m[0]) < MinIDDigits || !codeBoundary(text, start, end) || taken(start, end) ||
        measuredInside(ns, start, end)) continue
      ids.push(newNum(text, start, end, { role: "identifier" }))
    }
  }
  if (ids.length === 0) return ns
  const out = withoutOverlaps(ns, ids)
  out.sort((a, b) => a.start - b.start) // stable, as Go's SortStableFunc
  return out
}

/** Whether text[start:end] is a whole code: not part of a longer word or code, and not a version
 * ("v1.2.3", where a dot and a digit follow). */
function codeBoundary(text: string, start: number, end: number): boolean {
  if (start > 0) {
    const c = charBefore(text, start)
    if (wordLetter(c) || isDigit(c) || "-_/.".includes(c)) return false
  }
  if (end < text.length) {
    const c = charAt(text, end)
    if (wordLetter(c) || isDigit(c)) return false
    if ((c === "." || c === ",") && end + 1 < text.length && isDigit(charAt(text, end + 1))) return false
  }
  return true
}

/** Whether a number with a currency, unit or scale lies within [start, end). */
function measuredInside(ns: Num[], start: number, end: number): boolean {
  return ns.some((n) => n.start < end && n.end > start && (n.kind !== "plain" || n.unit !== "" || n.scale !== 0))
}

/** How many ASCII digits s holds. */
export function digitCount(s: string): number {
  let count = 0
  for (const c of s) if (c >= "0" && c <= "9") count++
  return count
}

/** What identifiers are compared by: the code without a number sign, in capitals, with ASCII
 * letters and digits only, so "#a-1043", "A1043" and "a_1043" are all "A1043". Digits of any script count
 * (normalize.ts). */
export function idKey(code: string): string {
  const s = trimSpace(normalize(code).text).replace(idPrefixRe, "")
  let out = ""
  for (const c of s) {
    if (c >= "a" && c <= "z") out += c.toUpperCase()
    else if (c >= "A" && c <= "Z" || c >= "0" && c <= "9") out += c
  }
  return out
}
