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

import type { MarkState, Status } from "./check.ts"
import type { Signed } from "./convert.ts"
import { signedCandidates } from "./convert.ts"
import type { Num } from "./extract.ts"
import { normalize } from "./normalize.ts"
import type { Value } from "./source.ts"
import { round } from "./text.ts"

/** How far a number may be from a source value, as a share of the value, and still be near. */
export const Tolerance = 0.05 // 5%
export const ApproxTolerance = 0.1 // 10%, for a hedged number ("about 40%")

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
  return { ...n, status: "not_found", match: undefined, ambiguous: false, places: 0, weak_because: "" }
}

/** Compares n with every value and returns the best match found. */
export function mark(n: Num, values: Value[]): MarkState {
  if (n.kind === "date") return markDate(n, values)
  let best = unmarked(n)
  let bestC: Signed | undefined
  let bestGap: Gap = Infinity
  for (const v of values) {
    for (const c of signedCandidates(n, v)) {
      const [st, g] = compare(n, c.as)
      if (!best.match || better(st, c, g, best.status, bestC!, bestGap)) {
        best = { ...unmarked(n), status: st, match: { ...v, as: c.as, how: c.how, unsigned: c.unsigned } }
        bestC = c
        bestGap = g
      }
    }
  }
  return best
}

/** A date is found only where a source has the same date, written the same way (in any script's
 * digits: ٢٠١٥-٠١-٠٧ is 2015-01-07). */
function markDate(n: Num, values: Value[]): MarkState {
  const want = normalize(n.text).text
  for (const v of values) {
    if (v.kind === "date" && normalize(v.text).text === want) {
      return { ...unmarked(n), status: "found", match: { ...v, as: 0, how: "", unsigned: false } }
    }
  }
  return unmarked(n)
}

/** Whether as, rounded to the answer's decimals, gives the answer's number; if not, whether it is
 * near; and how far apart they are. */
export function compare(n: Num, as: number): [Status, Gap] {
  let g = Math.abs(n.value - as)
  if (as !== 0) g /= Math.abs(as)
  else if (n.value !== 0) g = Infinity // nothing is near zero as a share of zero

  // step is the smallest change the answer's digits can show: 0.01 for "1.43", 1/60 for "16:00",
  // 1000 for "3.5만" (one decimal of ten thousand), 100000 for "1.5 million".
  let step = Math.pow(10, -n.decimals)
  if (n.scale > 0) step *= n.scale
  if (n.kind === "time") step = 1 / 60
  if (Math.abs(round(as / step) - n.value / step) < 1e-6) return ["found", g]

  const tol = n.approx ? ApproxTolerance : Tolerance
  return [g <= tol ? "near" : "not_found", g]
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
