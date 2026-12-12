// Step 5: mark found numbers that prove little. Port of weak.go.
//
// A tool result with a few dozen values almost always holds a 3 somewhere: a count, an hour, an
// index. So "It ran 3 times" is found whether or not the 3 came from the tool. A found number is
// marked weak when both:
//   - it is bare: no unit, currency, percent sign or time of day, so it could match anything; and
//   - it is a single digit (0-9, no decimals), or at least WeakPlaces different source values give it,
//     so there is no telling which one, if any, the answer meant.
//
// A weak number still traces to the tool; it just isn't evidence. Weak numbers don't count as
// quoted values for step 6, and a made-up-number rate should leave them out.

import type { MarkState } from "./check.ts"
import { signedCandidates } from "./convert.ts"
import type { Num } from "./extract.ts"
import { compare } from "./match.ts"
import type { Value } from "./source.ts"

/** A bare number that at least this many different source values give is weak. */
export const WeakPlaces = 3

/** Why a number was marked weak; "" when it isn't. */
export type WeakReason = "" | "a single digit" | "given by several values"

/** Whether n carries nothing that limits what it can match. */
export const isBare = (n: Num): boolean => n.kind === "plain" && n.unit === "" && n.role !== "identifier"

/** Why a found number is weak, or "" when it isn't. */
function weakReason(m: MarkState, places: number): WeakReason {
  if (m.status !== "found" || !isBare(m)) return ""
  if (m.decimals === 0 && m.value >= 0 && m.value <= 9) return "a single digit"
  if (places >= WeakPlaces) return "given by several values"
  return ""
}

/** How many different source values give n (status found in compare). */
export function places(n: Num, values: Value[]): number {
  return values.filter((v) => signedCandidates(n, v).some((c) => compare(n, c.as)[0] === "found")).length
}

/** Marks m weak when it proves little, recording why and in how many places it was found. */
export function markWeak(m: MarkState, values: Value[]): MarkState {
  if (m.status !== "found" || !isBare(m)) return m
  m = { ...m, places: places(m, values) }
  const r = weakReason(m, m.places)
  if (r !== "") m = { ...m, status: "weak", weak_because: r }
  return m
}
