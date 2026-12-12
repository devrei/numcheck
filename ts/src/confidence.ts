// Step 7: say how sure each mark is. Port of confidence.go.
//
// A status says what was found; confidence says how much that proves. "£42.50" found in a
// "total_gbp" field could hardly be chance. "12" found among sixty untyped numbers could well be.
// So each number that traces to the tool result (found, weak, derived) gets a confidence, with the
// doubts that lowered it. Near and not-found numbers trace to nothing, and get none.
//
// Each doubt is medium or low (see level), and the worst one decides: no doubts is high, any low
// doubt low, otherwise medium. Doubts don't add up: two often share a cause (a source that doesn't
// say 0.32 is a share is both why it was converted untyped and why so few digits count).

import type { MarkState } from "./check.ts"
import type { Conversion, Fit } from "./convert.ts"
import { candidates, typed, unitDropped, untyped } from "./convert.ts"
import { tracedBy } from "./equation.ts"
import type { Num } from "./extract.ts"
import type { Value } from "./source.ts"
import { places } from "./weak.ts"

/** How much a mark proves that its number came from the tool result. */
export type Confidence = "high" | "medium" | "low"

/** A reason a mark's confidence is not high. Weak numbers carry their weak reason as a low doubt.
 * "few digits shown" and "very few digits shown" apply against a value nothing describes: one step
 * of the last digit is over 2% of the number ("42%"), or over 10% ("0.5"), so a chance match is easy. */
export type Doubt =
  | "a single digit"
  | "given by several values"
  | "few digits shown"
  | "very few digits shown"
  | "unit left off" // "3" for 3 kWh
  | "converted though the source gives no unit" // 0.41 as 41%, nothing saying it is a share
  | "given by more than one value"
  | "sign left off" // "fell 5%" for -0.05
  | "read from words" // "a third"
  | "read two ways" // "1,234", 07/01/2015
  | "no year given" // "7 January" for 2015-01-07
  | "a bare number matched an identifier" // "Order 1043" for order_id 1043
  | "only the number of an identifier given" // "#7359776" for gift_card_7359776
  | "worked out from two values" // derived
  | "added up from values the answer lists" // a sum of three or more
  | "times a count the answer gives" // a written sum, "$146 × 3 passengers" (equation.ts)

/** How far a doubt lowers confidence. */
function level(d: Doubt): "medium" | "low" {
  return d === "a single digit" || d === "given by several values" || d === "very few digits shown" ? "low" : "medium"
}

/** How precise a number's digits are, as one step of its last digit over the number. Coarser than
 * these, a match against a value nothing describes could be chance. */
const fewDigitsStep = 0.02 // 2%: a doubt
const veryFewDigitsStep = 0.1 // 10%: a low doubt

/** m with its confidence and doubts. values are all the source values, for counting how many give
 * the number. */
export function confide(m: MarkState, values: Value[]): MarkState {
  if (m.status !== "found" && m.status !== "weak" && m.status !== "derived") return m
  const ds = doubts(m, values)
  let confidence: Confidence = "high"
  for (const d of ds) {
    const l = level(d)
    if (l === "low" || confidence === "high") confidence = l
  }
  return { ...m, confidence, doubts: ds }
}

/** A sum's result, worked out in the answer, with the confidence of its least sure number and all
 * their doubts: the arithmetic is checked exactly, so it adds none of its own. */
export function confideSum(m: MarkState, marks: MarkState[], counts: Set<number>): MarkState {
  const rank: Record<string, number> = { low: 0, medium: 1, high: 2, "": -1 }
  let confidence: Confidence = "high"
  const ds: Doubt[] = []
  const add = (d: Doubt) => {
    if (!ds.includes(d)) ds.push(d)
  }
  for (const i of m.equation!.operands) {
    if (counts.has(i)) {
      add("times a count the answer gives")
      if (confidence === "high") confidence = "medium"
      continue
    }
    const o = marks[tracedBy(marks, i)]
    if (rank[o.confidence]! < rank[confidence]!) confidence = o.confidence as Confidence
    o.doubts.forEach(add)
  }
  if (m.ambiguous) {
    add("read two ways")
    const l = level("read two ways")
    if (l === "low" || confidence === "high") confidence = l
  }
  return { ...m, confidence, doubts: ds }
}

/** What makes m prove less than it seems, in a fixed order. */
function doubts(m: MarkState, values: Value[]): Doubt[] {
  const out: Doubt[] = []
  if (m.status === "weak") out.push(m.weak_because as Doubt)
  if (m.status === "derived") {
    out.push(m.match?.more?.length ? "added up from values the answer lists" : "worked out from two values")
  }
  else if (m.status === "found" && m.match) out.push(...matchDoubts(m, values)) // a weak number's reason already says it all
  if (m.match?.unsigned) out.push("sign left off")
  if (m.words) out.push("read from words")
  if (m.ambiguous) out.push("read two ways")
  return out
}

/** The doubts about a found number's match with a single value. */
function matchDoubts(m: MarkState, values: Value[]): Doubt[] {
  const out: Doubt[] = []
  const match = m.match!
  if (m.kind === "date") {
    if (m.iso.startsWith("--")) out.push("no year given")
    return out
  }
  if (match.how === "as an identifier" || match.how === "the number in an identifier") {
    if (match.how === "the number in an identifier") out.push("only the number of an identifier given")
    if (m.role !== "identifier") out.push("a bare number matched an identifier")
    return out
  }
  if (m.kind === "time") return out // a time of day matches to the minute: chance is rare
  if (match.how === "as the number of entries") return out // a count the answer names: "2 passengers" for a list of two

  const c = fitOf(m, match, match.how)
  if (c === unitDropped) out.push("unit left off")
  else if (c === untyped && match.how !== "") out.push("converted though the source gives no unit")
  if (c !== typed) {
    const p = precision(m)
    if (p > veryFewDigitsStep) out.push("very few digits shown")
    else if (p > fewDigitsStep) out.push("few digits shown")
  }
  if (places(m, values) > 1) out.push("given by more than one value")
  return out
}

/** How well v suits n when compared as how: the fit of that candidate (convert.ts). */
function fitOf(n: Num, v: Value, how: Conversion): Fit {
  return candidates(n, v).find((c) => c.how === how)?.fit ?? untyped
}

/** One step of n's last digit as a share of n: 1/12 for "12", 0.01/42.5 for "£42.50". */
function precision(n: Num): number {
  if (n.value === 0) return Infinity
  let step = Math.pow(10, -n.decimals)
  if (n.scale > 0) step *= n.scale
  return step / Math.abs(n.value)
}
