// The result types, and check: the pipeline that runs the steps in index.ts in order. Port of check.go.

import type { Confidence, Doubt } from "./confidence.ts"
import { confide } from "./confidence.ts"
import type { Conversion } from "./convert.ts"
import { counts, markCounts } from "./count.ts"
import type { Decimal, Reading } from "./decimal.ts"
import { reading, readingNow, settle } from "./decimal.ts"
import type { DateOrder } from "./dates.ts"
import { settleDates } from "./dates.ts"
import type { Op } from "./derive.ts"
import { derive, sumOfQuoted } from "./derive.ts"
import type { Equation } from "./equation.ts"
import { checkEquations } from "./equation.ts"
import type { Kind, Num } from "./extract.ts"
import { extractNumbers } from "./extract.ts"
import type { Role } from "./identifiers.ts"
import { markJSON } from "./json.ts"
import { mark, rank } from "./match.ts"
import type { Source, Value } from "./source.ts"
import { sourceValues, valueKey } from "./source.ts"
import type { WeakReason } from "./weak.ts"
import { markWeak } from "./weak.ts"

/** What check found for one number.
 *  - "found": a source value gives it, once rounded the way the answer rounds it
 *  - "weak": found, but bare and easily matched, so it proves little (weak.ts)
 *  - "derived": no source value gives it, but two of them do: 1.43 kWh × 33p
 *  - "near": within Tolerance of a source value, but not a rounding of it
 *  - "not_found": nothing close; match, if any, is the closest value
 *  - "miscalculated": the answer writes out a sum, "$1,625 - $1,327 = $289", and the sum is wrong
 *    (equation.ts); equation says what it comes to */
export type Status = "found" | "weak" | "derived" | "near" | "not_found" | "miscalculated"

/** One number in the answer and what check found for it, as the Go library writes it in JSON: a
 * field with nothing to say is left out. */
export interface Mark {
  text: string
  /** Positions in the answer, in UTF-16 units (the Go library gives bytes). */
  start: number
  end: number
  value: number
  decimals: number
  kind: Kind
  /** "identifier" for a code like "A-1043", "position" for a date or time; left out for a quantity. */
  role?: Role
  /** A position's ISO 8601 form: "2015-01-07", "16:00", "14:30:15". */
  iso?: string
  unit?: string
  approx?: boolean
  signed?: boolean
  brackets?: boolean
  words?: boolean
  decimal_comma?: boolean
  scale?: number
  /** The reading not used, for a number like "1,234". */
  other?: { value: number; decimals: number; decimal_comma?: boolean; iso?: string }
  status: Status
  /** Missing when no source value could be compared at all, or the number is miscalculated. */
  match?: Match
  /** The number could be read two ways ("1,234") and nothing in the answer said which. */
  ambiguous?: boolean
  /** For a bare number found (found or weak): how many source values give it, and why it is weak. */
  places?: number
  weak_because?: WeakReason
  /** For a number that traces to the tool result (found, weak, derived): how much that proves, and
   * why it isn't more (confidence.ts). */
  confidence?: Confidence
  doubts?: Doubt[]
  /** The sum the answer writes out to give this number, if any (equation.ts). A derived number with
   * an equation is worked out in the answer, and has no match. */
  equation?: Equation
}

/** A source value as the Go library writes it in JSON. */
export interface ValueJSON {
  source: string
  path: string
  value: number
  kind: Kind
  role?: Role
  iso?: string
  unit?: string
  text?: string
}

/** The source value a number was compared with. */
export interface Match extends ValueJSON {
  /** The source value in the answer's terms: 0.4127 as 41.27 for "41%". */
  as: number
  /** How the source value was rewritten to compare, if at all. */
  how?: Conversion
  /** The source value is negative and the answer writes it without its sign ("fell 5%"). */
  unsigned?: boolean
  /** The source value is negative and the answer writes it in brackets, as accounts do ("(£12)"). */
  brackets?: boolean
  /** For a derived number only: the value above is the first operand, with the second, and more
   * any others (a sum of several values the answer quotes, derive.ts). */
  op?: Op
  with?: ValueJSON
  more?: ValueJSON[]
  /** "1.43 kWh × 33p", each value as its source has it. */
  working?: string
}

/** A mark while check works on it: every field present. */
export interface MarkState extends Num {
  status: Status
  match?: MatchState
  ambiguous: boolean
  places: number
  weak_because: WeakReason
  confidence: Confidence | ""
  doubts: Doubt[]
  equation?: Equation
}

/** A match while check works on it. */
export interface MatchState extends Value {
  as: number
  how: Conversion
  unsigned: boolean
  brackets?: boolean
  op?: Op
  with?: Value
  more?: Value[]
  working?: string
}

/** Options change how check reads an answer. */
export interface Options {
  /** The answer's decimal mark; "auto" (the default) works it out (see decimal.ts). */
  decimal?: Decimal
  /** Day or month first in dates like 07/01/2015; "auto" (the default) works it out (see dates.ts). */
  dateOrder?: DateOrder
}

/** Marks every number in answer against the numbers in sources. */
export function check(answer: string, sources: Source[], options: Options = {}): Mark[] {
  return checkStates(answer, sources, options).map(markJSON)
}

/** check, before the marks are trimmed to what the Go library writes in JSON. */
export function checkStates(answer: string, sources: Source[], options: Options = {}): MarkState[] {
  // Step 1 and 2: the answer's numbers, with doubtful readings settled where the answer allows.
  const numbers = settleDates(settle(extractNumbers(answer), options.decimal ?? "auto"), options.dateOrder ?? "auto")

  // Step 3: every number in every source.
  const values = sources.flatMap(sourceValues)

  // Step 4: compare each number with every value. A number still read two ways is marked
  // both ways, and the better mark is kept.
  let marks = numbers.map((n) => markBothReadings(n, values))

  // Step 5: found numbers that prove little become weak. A number that names a list's size, "2
  // passengers", is found as that count instead.
  marks = marks.map((m) => markWeak(m, values))
  marks = markCounts(marks, sources.flatMap(counts))

  // Step 6: numbers not found may be worked out from two values, or be the sum of several the
  // answer quotes. Values the answer quotes elsewhere are preferred, so collect those first (weak
  // numbers don't count as quotes). A near number may be a value got slightly wrong, so it is
  // worked out only from values the answer quotes: "$327 ($198 + $129)" beside a $330 fare.
  const quoted = quotedValues(marks, -1)
  marks.forEach((m, i) => {
    if (m.status === "not_found") marks[i] = deriveMark(m, values, quoted)
    else if (m.status === "near") marks[i] = deriveNear(marks, i, values)
    if (marks[i].status === "not_found" || marks[i].status === "near") {
      const s = sumOfQuoted(marks[i], marks, i)
      if (s) marks[i] = { ...marks[i], status: "derived", match: s }
    }
  })

  // Step 7: how much each mark proves.
  marks = marks.map((m) => confide(m, values))

  // Step 8: the sums the answer writes out, checked.
  return checkEquations(answer, marks)
}

/** Marks n, and when n is still read two ways, keeps the reading that marks better. */
function markBothReadings(n: Num, values: Value[]): MarkState {
  let m = mark(n, values)
  if (!n.other) return m
  const other = mark(reading(n, n.other), values)
  if (rank(other.status) > rank(m.status)) {
    other.other = readingNow(n) // the reading not used
    m = other
  }
  return { ...m, ambiguous: true }
}

/** Tries to derive a not-found number, in each reading it may have. */
function deriveMark(m: MarkState, values: Value[], quoted: Set<string>): MarkState {
  const tries: Num[] = [m]
  if (m.other) tries.push(reading(m, m.other))
  for (const n of tries) {
    const d = derive(n, values, quoted)
    if (d) return { ...n, status: "derived", match: d, ambiguous: m.ambiguous, places: 0, weak_because: "", confidence: "", doubts: [] }
  }
  return m
}

/** Works out the near number marks[i] from two values other numbers in the answer quote, or leaves
 * it near. */
function deriveNear(marks: MarkState[], i: number, values: Value[]): MarkState {
  const others = quotedValues(marks, i)
  const d = deriveMark(marks[i], values, others)
  if (d.status !== "derived" || !others.has(valueKey(d.match!)) || !others.has(valueKey(d.match!.with!))) return marks[i]
  return d
}

/** The source values the answer's found or near numbers came from, leaving out marks[skip]. */
function quotedValues(marks: MarkState[], skip: number): Set<string> {
  const quoted = new Set<string>()
  marks.forEach((m, i) => {
    if (i !== skip && (m.status === "found" || m.status === "near") && m.match) quoted.add(valueKey(m.match))
  })
  return quoted
}

export type { Reading }
