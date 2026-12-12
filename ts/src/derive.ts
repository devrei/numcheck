// Step 6: look for numbers worked out from two source values. Port of derive.go.
//
// A number no source value gives may still come from two of them: 1.43 kWh × 33p = £0.47.
// Two of a few hundred values combine into almost anything, so derive is strict:
//   - only values whose source says what they are (pence, kWh, a share, a "price") take part;
//   - only these combinations, whose units fit together:
//     energy × price          → money   (1.43 kWh × 33p a kWh = 47.19p)
//     share × anything        → that thing (0.25 × £120 = £30)
//     a + b, a − b            → the same measure (1 kWh + 1.5 kWh)
//     a ÷ b, of one measure   → a share (1 kWh ÷ 1.5 kWh = 67%)
//   - the result must round exactly to the answer's number (found in compare), not just be near.
//
// When several pairs fit, the pair using more values the answer quotes elsewhere wins (a model
// working something out tends to use figures it has just given), then the closer one.

import type { MarkState, MatchState } from "./check.ts"
import { sourceText } from "./explain.ts"
import type { Num } from "./extract.ts"
import { compare } from "./match.ts"
import type { Value } from "./source.ts"
import { valueKey } from "./source.ts"

/** How two values were combined. */
export type Op = "×" | "÷" | "+" | "−"

/** What a quantity measures: "energy", "power", "share" (shares and percentages), or "money £"
 * for amounts in one currency (pounds and pence are one measure). Amounts of one measure can be
 * added and compared. */
type Measure = string
const Energy = "energy", Power = "power", Ratio = "share"
const moneyIn = (currency: string): Measure => "money " + currency
const isMoney = (m: Measure): boolean => m.startsWith("money ")

/** A measure and the factor that turns a value into the measure's base unit (pounds, Wh, W, or a
 * 0-1 share): 33p is 0.33 pounds, 1.43 kWh is 1430 Wh, 41% is 0.41. */
interface Quantity {
  measure: Measure
  factor: number
}

/** What an answer's number measures; undefined for bare numbers, times and dates, which are never derived. */
function quantityOf(n: Num): Quantity | undefined {
  switch (n.kind) {
    case "money": return moneyQuantity(n.unit)
    case "percent": return { measure: Ratio, factor: 0.01 }
    case "multiple": return { measure: Ratio, factor: 1 } // "twice as much": one value ÷ another = 2
    case "plain": return unitQuantity(n.unit)
  }
  return undefined
}

/** What a source value measures; undefined when its source doesn't say. */
function valueQuantity(v: Value): Quantity | undefined {
  switch (v.kind) {
    case "money": return moneyQuantity(v.unit)
    case "percent": return { measure: Ratio, factor: 0.01 }
    case "share": return { measure: Ratio, factor: 1 }
    case "plain": return unitQuantity(v.unit)
  }
  return undefined
}

function moneyQuantity(unit: string): Quantity | undefined {
  if (unit === "") return { measure: moneyIn(""), factor: 1 } // a source's "price" that names no currency (source.ts)
  if (unit === "p") return { measure: moneyIn("£"), factor: 0.01 }
  return { measure: moneyIn(unit), factor: 1 }
}

function unitQuantity(unit: string): Quantity | undefined {
  switch (unit) {
    case "Wh": return { measure: Energy, factor: 1 }
    case "kWh": return { measure: Energy, factor: 1000 }
    case "W": return { measure: Power, factor: 1 }
    case "kW": return { measure: Power, factor: 1000 }
  }
  return undefined
}

/** A source value that may take part, in its measure's base unit. */
interface Operand {
  v: Value
  q: Quantity
  base: number
}

/** The pair of source values that gives n, or undefined. */
export function derive(n: Num, values: Value[], quoted: Set<string>): MatchState | undefined {
  const want = quantityOf(n)
  if (!want) return undefined
  const ops: Operand[] = []
  for (const v of values) {
    const q = valueQuantity(v)
    if (q && q.measure === moneyIn("") && isMoney(want.measure)) {
      q.measure = want.measure // money in no named currency is taken to be the answer's
    }
    if (q) ops.push({ v, q, base: v.value * q.factor })
  }

  let best: MatchState | undefined
  let bestGap = Infinity
  let bestQuoted = -1
  // try keeps a result that gives n, if it beats the best so far.
  const tryPair = (a: Operand, b: Operand, op: Op, result: number, measure: Measure) => {
    if (measure !== want.measure || !Number.isFinite(result)) return
    const as = result / want.factor
    const [st, g] = compare(n, as)
    if (st !== "found") return
    const q = [a.v, b.v].filter((v) => quoted.has(valueKey(v))).length
    if (q > bestQuoted || (q === bestQuoted && g < bestGap - 1e-12)) {
      best = {
        ...a.v, as, how: "", unsigned: false, op, with: { ...b.v },
        working: sourceText(a.v) + " " + op + " " + sourceText(b.v),
      }
      bestGap = g
      bestQuoted = q
    }
  }

  ops.forEach((a, i) => {
    ops.forEach((b, j) => {
      if (i === j) return
      if (a.q.measure === Energy && isMoney(b.q.measure)) {
        // Energy at a price a kWh: base energy is Wh, so divide by 1000.
        tryPair(a, b, "×", (a.base / 1000) * b.base, b.q.measure)
      } else if (a.q.measure === Ratio && b.q.measure !== Ratio) {
        // A share of something is that thing.
        tryPair(a, b, "×", a.base * b.base, b.q.measure)
      }
      if (a.q.measure === b.q.measure) {
        if (i < j) tryPair(a, b, "+", a.base + b.base, a.q.measure) // a + b and b + a are the same
        tryPair(a, b, "−", a.base - b.base, a.q.measure)
        if (b.base !== 0) tryPair(a, b, "÷", a.base / b.base, Ratio)
      }
    })
  })
  return best
}

/** A run of three or more numbers the answer quotes, one after another, that add up to n, the
 * answer's number at marks[self]: "$186.06, $202.13 and $339.85: $728.04 in all". Two values come
 * from any in the source (derive), but a total of more comes only from numbers the answer itself
 * lists, in the order it lists them: so many values sum to almost anything. Only found numbers of
 * n's measure count, read as their source values. */
export function sumOfQuoted(n: Num, marks: MarkState[], self: number): MatchState | undefined {
  const want = quantityOf(n)
  if (!want) return undefined
  const items: Operand[] = []
  marks.forEach((m, j) => {
    if (j === self || m.status !== "found" || !m.match || m.match.unsigned || m.match.brackets) return
    const q = valueQuantity(m.match)
    if (q && q.measure === moneyIn("") && isMoney(want.measure)) {
      q.measure = want.measure // money in no named currency is taken to be the answer's
    }
    if (q && q.measure === want.measure) items.push({ v: m.match, q, base: m.match.value * q.factor })
  })
  for (let a = 0; a < items.length; a++) {
    let sum = 0
    for (let b = a; b < items.length; b++) {
      sum += items[b].base
      if (b - a < 2) continue
      const as = sum / want.factor
      if (compare(n, as)[0] !== "found") continue
      const run = items.slice(a, b + 1).map((it) => valueOf(it.v))
      return {
        ...run[0], as, how: "", unsigned: false, op: "+", with: run[1], more: run.slice(2),
        working: run.map(sourceText).join(" + "),
      }
    }
  }
  return undefined
}

/** The source value a match came from, without what the match adds. */
function valueOf(m: Value): Value {
  const { as: _as, how: _how, unsigned: _u, brackets: _b, op: _op, with: _w, more: _m, working: _wk, ...v } = m as MatchState
  return v
}
