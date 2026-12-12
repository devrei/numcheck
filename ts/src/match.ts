// Step 4b: compare an answer's number with every source value, and keep the best match. Port of
// match.go.
//
// For each source value, each of its candidates (convert.ts) is compared with the number:
//   - found: the candidate, rounded to the decimals the answer shows, is the answer's number.
//     41.27 is found as "41%"; 41.6 is not (it rounds to 42).
//   - near: not a rounding, but within Tolerance of the candidate (ApproxTolerance when the answer
//     hedges with "about", "roughly", ...).
//   - not_found: neither. The closest candidate is kept, to say what the answer might have meant.
//
// When several values match, better decides which one the mark names.

import type { MarkState, MatchState, Status } from "./check.ts"
import type { Conversion, Signed } from "./convert.ts"
import { guessedNear, signedCandidates } from "./convert.ts"
import type { Num } from "./extract.ts"
import { digitCount, idKey, MinIDDigits } from "./identifiers.ts"
import { normalize } from "./normalize.ts"
import type { Value } from "./source.ts"
import { hasKnownUnit, isBareWhole } from "./source.ts"
import { formatFloat, round } from "./text.ts"

/** How far a number may be from a source value, as a share of the value, and still be near. */
export const Tolerance = 0.05 // 5%
export const ApproxTolerance = 0.1 // 10%, for a hedged number ("about 40%")

/** How far a time of day may be from a source's and still be near, in minutes. A position has no
 * size to take a share of, so this is a distance on the clock, measured either way round midnight. */
export const TimeTolerance = 15
export const ApproxTimeTolerance = 30 // for a hedged time ("around 4 p.m.")

/** Orders statuses for choosing between matches: a found match beats a near one. */
export function rank(s: Status): number {
  switch (s) {
    case "found": return 3
    case "derived": return 2
    case "near": return 1
  }
  return 0
}

/** How far apart two numbers are, as a share of the source's: 0.02 is 2% apart. */
type Gap = number

/** A mark for n with nothing found yet. */
export function unmarked(n: Num): MarkState {
  return { ...n, status: "not_found", match: undefined, ambiguous: false, places: 0, weak_because: "", confidence: "", doubts: [] }
}

/** Compares n with every value and returns the best match found. */
export function mark(n: Num, values: Value[]): MarkState {
  if (n.kind === "date") return markDate(n, values)
  if (n.role === "identifier") return markIdentifier(n, values)
  let best = unmarked(n)
  let bestC: Signed | undefined
  let bestGap: Gap = Infinity
  for (const v of values) {
    for (const c of signedCandidates(n, v)) {
      const [st, g] = compare(n, c.as)
      if (guessedNear(st, c)) continue
      if (!best.match || better(st, c, g, best.status, bestC!, bestGap)) {
        best = { ...unmarked(n), status: st, match: { ...v, as: c.as, how: c.how, unsigned: c.unsigned, ...(c.brackets ? { brackets: true } : {}) } }
        bestC = c
        bestGap = g
      }
    }
  }
  if (best.status !== "found" && mayName(n)) {
    // "Order 1043": a bare whole number may be an identifier the source names.
    const [v, st, how] = nameMatch(idKey(n.text), values, false)
    if (st === "found") return { ...unmarked(n), status: "found", match: identifierMatch(v!, how) }
  }
  return best
}

/** An identifier is found only where a source names the same code (see idKey), and is near where a
 * code differs by one character or two swapped ones: "A-1045" for "A-1043". */
function markIdentifier(n: Num, values: Value[]): MarkState {
  const [v, st, how] = nameMatch(idKey(n.text), values, true)
  if (st === "not_found") return unmarked(n)
  return { ...unmarked(n), status: st, match: identifierMatch(v!, how) }
}

/** Whether a bare number in the answer may also be an identifier: a whole number with at least
 * MinIDDigits digits and nothing written around it ("Order 1043", not "3" or "1.5"). */
function mayName(n: Num): boolean {
  return isBareWhole(n) && digitCount(normalize(n.text).text) >= MinIDDigits
}

/** The source value that names the code want, preferring an identifier, then an either value
 * ("Room 101"), then, for a code that is all digits ("#1043"), a whole number nothing describes.
 * Failing those, want may be the number of an identifier made of words and a number (codeNumber):
 * "#7359776" for gift_card_7359776. With near, a value one typo away is near when nothing else
 * names it. */
function nameMatch(want: string, values: Value[], near: boolean): [Value | undefined, Status, Conversion] {
  let best: Value | undefined, close: Value | undefined, byNumber: Value | undefined
  let bestRank = -1
  for (const v of values) {
    let rank = -1
    if (v.role === "identifier") rank = 2
    else if (v.role === "either") rank = 1
    else if (!hasKnownUnit(v) && v.value >= 0 && v.value === Math.trunc(v.value)) rank = 0
    if (rank < 0) continue
    const key = idKey(valueCode(v))
    if (key === want && rank > bestRank) {
      best = v
      bestRank = rank
    }
    if (rank === 2 && !byNumber && codeNumber(valueCode(v)) === want) byNumber = v
    if (near && rank > 0 && !close && oneTypo(key, want)) close = v
  }
  if (bestRank >= 0) return [best, "found", "as an identifier"]
  if (byNumber) return [byNumber, "found", "the number in an identifier"]
  if (close) return [close, "near", "as an identifier"]
  return [undefined, "not_found", ""]
}

/** A code made of words and then a number, as programs name records: lower-case words joined by
 * underscores, gift_card_7359776, certificate_7504069. Codes written for people keep their letters
 * as part of the code, and the number alone is not it: "SKU-20417", "A-1043", "#W5565470". */
const wordCodeRe = /^[a-z]{2,}(?:_[a-z]{2,})*_([0-9]{3,})$/

/** The number of a code made of words and a number ("7359776" for gift_card_7359776), or "". */
function codeNumber(code: string): string {
  return wordCodeRe.exec(code)?.[1] ?? ""
}

/** A value written as a code: its text, or for a JSON number its digits. */
export function valueCode(v: { value: number; text?: string }): string {
  return v.text ? v.text : formatFloat(v.value)
}

function identifierMatch(v: Value, how: Conversion): MatchState {
  return { ...v, as: v.value, how, unsigned: false }
}

/** Whether two codes of the same length, at least MinIDDigits long, differ in one character or in
 * two neighbouring characters swapped. */
function oneTypo(a: string, b: string): boolean {
  if (a.length !== b.length || a.length < MinIDDigits || a === b) return false
  let first = 0
  while (a[first] === b[first]) first++
  if (a.slice(first + 1) === b.slice(first + 1)) return true // one character differs
  return first + 1 < a.length && a[first] === b[first + 1] && a[first + 1] === b[first] &&
    a.slice(first + 2) === b.slice(first + 2)
}

/** A date is found only where a source has the same date: the same ISO 8601 form, however each is
 * written (٢٠١٥-٠١-٠٧ is 2015-01-07). */
function markDate(n: Num, values: Value[]): MarkState {
  for (const v of values) {
    if (v.kind === "date" && sameDate(n.iso, v.iso)) {
      return { ...unmarked(n), status: "found", match: { ...v, as: 0, how: "", unsigned: false } }
    }
  }
  return unmarked(n)
}

/** Whether two ISO 8601 dates are the same day. A date without a year ("--01-07") is the same day
 * as that date in any year. */
function sameDate(a: string, b: string): boolean {
  if (a.startsWith("--") && b.length === "2015-01-07".length) return a.slice(1) === b.slice(4)
  if (b.startsWith("--") && a.length === "2015-01-07".length) return b.slice(1) === a.slice(4)
  return a === b
}

/** Whether as, rounded to the answer's decimals, gives the answer's number; if not, whether it is
 * near; and how far apart they are. */
export function compare(n: Num, as: number): [Status, Gap] {
  if (n.kind === "time") return compareTime(n, as)
  let g = Math.abs(n.value - as)
  if (as !== 0) g /= Math.abs(as)
  else if (n.value !== 0) g = Infinity // nothing is near zero as a share of zero

  // step is the smallest change the answer's digits can show: 0.01 for "1.43", 1/60 for "16:00",
  // 1000 for "3.5만" (one decimal of ten thousand), 100000 for "1.5 million".
  let step = Math.pow(10, -n.decimals)
  if (n.scale > 0) step *= n.scale
  if (Math.abs(round(as / step) - n.value / step) < 1e-6) return ["found", g]

  const tol = n.approx ? ApproxTolerance : Tolerance
  return [g <= tol ? "near" : "not_found", g]
}

/** Compares a time of day with as, an hour of the day (14.5 is 14:30): found when as, rounded to
 * the minute (to the second when the answer shows seconds), is the answer's time; near within
 * TimeTolerance. The gap is the distance on the clock as a share of a day. */
function compareTime(n: Num, as: number): [Status, Gap] {
  const step = n.iso.length === "14:30:15".length ? 1 / 3600 : 1 / 60
  const g = clockDistance(n.value, as)
  if (clockDistance(n.value, round(as / step) * step) < 1e-6) return ["found", g / 24]
  const tol = (n.approx ? ApproxTimeTolerance : TimeTolerance) / 60
  return [g <= tol + 1e-9 ? "near" : "not_found", g / 24]
}

/** How many hours apart two hours of the day are, either way round midnight: 23:50 and 00:05 are a
 * quarter of an hour apart. */
function clockDistance(a: number, b: number): number {
  const d = Math.abs(a - b) % 24
  return Math.min(d, 24 - d)
}

/** Whether a new match beats the best so far. In order:
 *  1. the better status (found beats near beats not found);
 *  2. the better fit: a value whose source says what it is, then one nothing describes, then one
 *     whose unit the answer leaves off (convert.ts);
 *  3. a value whose sign the answer keeps beats one it drops ("fell 5%" for -0.05, convert.ts);
 *  4. the closer value;
 *  5. a value compared as it is beats one that needed a conversion. */
function better(st: Status, c: Signed, g: Gap, bestSt: Status, bestC: Signed, bestGap: Gap): boolean {
  if (rank(st) !== rank(bestSt)) return rank(st) > rank(bestSt)
  if (c.fit !== bestC.fit) return c.fit > bestC.fit
  if (c.unsigned !== bestC.unsigned) return !c.unsigned
  if (Math.abs(g - bestGap) > 1e-12) return g < bestGap
  return c.how === "" && bestC.how !== ""
}
