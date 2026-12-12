// Step 4a: the ways a source value may be written in the answer. Port of convert.go.
//
// A source may hold 0.41 where the answer says 41%, 47.3 (pence) where it says £0.47, or 1432 (Wh)
// where it says 1.43 kWh. candidates lists each way a value may appear, so step 4b can compare
// the answer's number with each.
//
// What a value may become depends on what its source says it is (source.ts reads that from JSON
// key names):
//   - A value with a known kind or unit becomes only what fits: a share becomes a percentage,
//     pence become pounds, Wh become kWh. It never becomes something else, so 42.1 Wh can't
//     pass for 42%.
//   - A value with no known kind or unit may become any of the usual forms. Such matches rank
//     below matches with known units (see better in match.ts).

import type { Status } from "./check.ts"
import type { Num } from "./extract.ts"
import type { Value } from "./source.ts"
import { hasKnownUnit } from "./source.ts"

/** How a source value was rewritten to compare it with the answer's number; "" for not at all. */
export type Conversion =
  | ""
  | "as a percentage" // 0.41 → 41%
  | "pence as pounds" // 47.3 → £0.473
  | "pounds as pence" // 0.47 → 47p
  | "Wh as kWh" // 1432 → 1.432 kWh
  | "kWh as Wh"
  | "W as kW"
  | "kW as W"
  | "as an identifier" // "#1043" for an order_id of 1043 (match.ts)
  | "the number in an identifier" // "#7359776" for gift_card_7359776 (match.ts)
  | "as the number of entries" // "2 passengers" for a list of two (count.ts)

/** How well a value's kind suits the answer's number, for ranking matches (better, match.ts). */
export const unitDropped = 0 // the source gives a unit the answer leaves off: 3 kWh for "3 times"
export const untyped = 1 // the source doesn't say what the value is
export const typed = 2 // the source says what the value is, and it is what the answer writes
export type Fit = typeof unitDropped | typeof untyped | typeof typed

/** One way a source value may appear in the answer. */
export interface Candidate {
  /** The value in the answer's terms. */
  as: number
  /** How it got there. */
  how: Conversion
  fit: Fit
}

/** A candidate that may have dropped the source value's minus sign. */
export interface Signed extends Candidate {
  /** A negative value written without its sign: "fell 5%" for -0.05. */
  unsigned: boolean
  /** A negative value written in brackets, as accounts do: "(£12)" for -12. */
  brackets?: boolean
}

/** The conversions between the energy and power units the answer may use, by "from>to". */
const unitScales: Record<string, { factor: number; how: Conversion }> = {
  "Wh>kWh": { factor: 1 / 1000, how: "Wh as kWh" }, "kWh>Wh": { factor: 1000, how: "kWh as Wh" },
  "W>kW": { factor: 1 / 1000, how: "W as kW" }, "kW>W": { factor: 1000, how: "kW as W" },
}

/** The ways v may appear as the answer's number n. None means they can't be compared. */
export function candidates(n: Num, v: Value): Candidate[] {
  if (v.kind === "date" || v.role === "identifier") return [] // dates and identifiers are compared as text, in mark
  if (!hasKnownUnit(v)) return untypedCandidates(n, v)
  const same: Candidate[] = [{ as: v.value, how: "", fit: typed }]
  switch (n.kind) {
    case "percent":
      if (v.kind === "percent") return same
      if (v.kind === "share") return [{ as: v.value * 100, how: "as a percentage", fit: typed }]
      break
    case "money":
      if (v.kind !== "money") break
      if (v.unit === n.unit || v.unit === "") return same // "" is money in a currency the source doesn't name
      if (v.unit === "p") return [{ as: v.value / 100, how: "pence as pounds", fit: typed }]
      if (n.unit === "p") return [{ as: v.value * 100, how: "pounds as pence", fit: typed }]
      break
    case "time":
      if (v.kind === "time") return same
      break
    case "multiple":
      if (v.kind === "share" || v.kind === "multiple") return same // a ratio: "twice as much" against ratio 2.03; "3x" against "3x"
      break
    case "plain": {
      if (v.kind === "percent" || v.kind === "money" || v.kind === "time") return same // "33" may be 33p written without its unit
      if (n.unit === "" && v.kind === "plain") return [{ as: v.value, how: "", fit: unitDropped }] // "3" may be 3 kWh written without its unit
      if (n.unit === "") return [] // a share (0.41) is not written as a bare 0.41 in prose
      if (v.unit === n.unit) return same
      const s = unitScales[`${v.unit}>${n.unit}`]
      if (s) return [{ as: v.value * s.factor, how: s.how, fit: typed }]
      break
    }
  }
  return []
}

/** Whether a value with no unit may be read as pence: a whole number of 100 or more. Small numbers,
 * 5 or 50, fill policy text, and read as pence they match change by chance. */
function mayBePence(x: number): boolean {
  return x >= 100 && x === Math.trunc(x)
}

/** Whether c only comes near through a guess: a value with no unit read as pence. Close to a guessed
 * reading says nothing ("$100" against a card ending 9812), so such a candidate is used only when it
 * matches, not even as the closest value. */
export function guessedNear(st: Status, c: Signed): boolean {
  return st === "near" && c.fit === untyped && c.how === "pence as pounds"
}

/** A value nothing describes may be the number as it is, or in the usual rewritings for the way
 * the answer writes its number. */
function untypedCandidates(n: Num, v: Value): Candidate[] {
  const as: Candidate[] = [{ as: v.value, how: "", fit: untyped }]
  if (n.kind === "percent") {
    if (Math.abs(v.value) <= 1) as.push({ as: v.value * 100, how: "as a percentage", fit: untyped })
  } else if (n.kind === "money") {
    if (n.unit === "p") as.push({ as: v.value * 100, how: "pounds as pence", fit: untyped })
    else if (mayBePence(v.value)) as.push({ as: v.value / 100, how: "pence as pounds", fit: untyped })
  } else if (n.kind === "plain") {
    if (n.unit === "kWh") as.push({ as: v.value / 1000, how: "Wh as kWh", fit: untyped })
    if (n.unit === "kW") as.push({ as: v.value / 1000, how: "W as kW", fit: untyped })
    if (n.unit === "Wh") as.push({ as: v.value * 1000, how: "kWh as Wh", fit: untyped })
    if (n.unit === "W") as.push({ as: v.value * 1000, how: "kW as W", fit: untyped })
  }
  return as
}

/** The candidates for v, plus, when v is negative and the answer wrote n without a sign, each of
 * them without the minus: an answer says "fell 5%" or "a loss of £3" where the source has -0.05 or
 * -3. Money in brackets, "(£12)", is the way accounts write a negative, so its sign isn't left off.
 * An answer that writes a sign must match it: "+5%" is not -5%. */
export function signedCandidates(n: Num, v: Value): Signed[] {
  const out: Signed[] = []
  for (const c of candidates(n, v)) {
    out.push({ ...c, unsigned: false })
    if (!n.signed && v.value < 0) out.push({ ...c, as: -c.as, unsigned: !n.brackets, brackets: n.brackets })
  }
  return out
}
