// numcheck checks every number in an AI answer against the tool results the model was given.
// TypeScript port of the Go library github.com/devrei/numcheck; both pass testdata/cases.json.
//
// check runs these steps in order (see checkStates in check.ts). Each step lives in its own file,
// named as in the Go library:
//
//  1. Find the numbers in the answer (extract.ts), in any script's digits (normalize.ts), Chinese
//     and Japanese numerals (numerals.ts), large-number words and units (scale.ts), fractions and
//     multiples (fractions.ts) and signs (sign.ts), with hedge, percent and clock words in many
//     languages (words.ts) and about 40 currencies (currency.ts), skipping a numbered list's
//     "1." "2." (markdown.ts).
//  2. Settle numbers like "1,234" that two languages read differently (decimal.ts).
//  3. List the numbers in each tool result, reading units from JSON key names (source.ts).
//  4. Compare each number with every source value (convert.ts, match.ts): found, near or not found.
//  5. Mark found numbers that prove little as weak (weak.ts).
//  6. Look for numbers not found among two source values combined: derived (derive.ts).
//  7. Say how sure each traced mark is: confidence and doubts (confidence.ts).
//  8. Check the sums the answer writes out: worked out in the answer, or miscalculated (equation.ts).
//
// explain.ts says what was found in words; json.ts gives results the Go library's JSON shape.
//
//     import { check, explain } from "numcheck"
//     for (const m of check(answer, [{ name: "timing", data: toolResult }])) console.log(explain(m))

import { extractNumbers } from "./extract.ts"
import type { NumberJSON } from "./json.ts"
import { numberJSON } from "./json.ts"

export { check } from "./check.ts"
export type { Mark, Match, Options, Status, ValueJSON } from "./check.ts"
export type { Confidence, Doubt } from "./confidence.ts"
export type { Conversion } from "./convert.ts"
export type { DateOrder } from "./dates.ts"
export type { Decimal } from "./decimal.ts"
export type { Op } from "./derive.ts"
export type { Equation } from "./equation.ts"
export { explain, gives, rewritten, shown, sourceText } from "./explain.ts"
export type { Kind } from "./extract.ts"
export { MinIDDigits } from "./identifiers.ts"
export type { Role } from "./identifiers.ts"
export type { NumberJSON } from "./json.ts"
export { ApproxTimeTolerance, ApproxTolerance, TimeTolerance, Tolerance } from "./match.ts"
export { sourceValues } from "./source.ts"
export type { Source, Value } from "./source.ts"
export { WeakPlaces } from "./weak.ts"
export type { WeakReason } from "./weak.ts"

/** The numbers in text, in order, as the Go library's Extract gives them. */
export function extract(text: string): NumberJSON[] {
  return extractNumbers(text).map(numberJSON)
}
