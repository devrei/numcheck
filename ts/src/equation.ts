// Step 8: check the sums the answer writes out. Port of equation.go.
//
// An answer often shows its working: "$1,625 - $1,327 = $298", "($464 + $202) × 3 = $1,998", or
// the result first with its working in brackets, "$314 ($137 + $177)". Step 6 searches the tool
// result for values that give a number; here nothing is searched for. The working is done with the
// numbers as the answer writes them, and the result either agrees or it doesn't:
//   - it agrees, and every number in the working traces to the tool result (found, weak or
//     derived, by step 6 or by an earlier sum here): the result is derived, worked out in the
//     answer. A sum can build on an earlier one, so "$1,625 - $1,327 = $298" traces when $1,327
//     does. It is as sure as its least sure number (confidence.ts).
//   - it disagrees: the result is miscalculated, whatever else gives it. "$1,625 - $1,327 = $289"
//     is wrong even with $289 somewhere in the tool result.
//
// Only plain numbers and money count, in working that is nothing but numbers, + − × ÷ and
// brackets, with up to two words after a number ("× 3 passengers"). A percentage, date, time or
// identifier, a hedged number ("about $300"), or anything else in the working, and the sum is left
// alone: a sum read wrongly would blame the model for a mistake it didn't make.

import type { MarkState } from "./check.ts"
import { confideSum } from "./confidence.ts"
import type { Num } from "./extract.ts"
import { compare } from "./match.ts"
import { tail } from "./words.ts"

/** A sum the answer writes out, recorded on the mark of its result. */
export interface Equation {
  /** The working as written, without the result or Markdown emphasis: "$1,625 - $1,327". */
  working: string
  /** Positions of the working in the answer, as written, in UTF-16 units (the Go library gives bytes). */
  start: number
  end: number
  /** The marks the working uses, by index into check's result. */
  operands: number[]
  /** What the working comes to, in the result's terms. */
  gives: number
  /** The result agrees with gives, rounded the way the answer rounds. */
  holds: boolean
}

/** What may stand between two numbers of a working: up to two words after the first number,
 * closing brackets, one operator, opening brackets. A hyphen or en dash is a minus only with space on
 * both sides: "5-7 business days" is a range. */
const operatorGapRe = /^((?:[ \t]*\p{L}+){0,2})[ \t*]*((?:\)[ \t*]*)*)([+−×x*/÷]|[ \t][-–][ \t])[ \t*]*((?:\([ \t*]*)*)$/u
/** What may stand between the last number of a working and its result. */
const equalsGapRe = /^((?:[ \t]*\p{L}+){0,2})[ \t*]*((?:\)[ \t*]*)*)[=＝][ \t*]*$/u
/** The brackets that may open a working: "(" in "($464 + $202) × 3". */
const openGapRe = /((?:\([ \t*]*)*)$/u
/** A result followed by its working in brackets. */
const bracketOpenRe = /^[ \t]*\([ \t]*$/u
const bracketCloseRe = /^((?:[ \t]*\p{L}+){0,2})[ \t]*\)/u

/** Removes Markdown bold and italic marks from a working as it is reported. */
const emphasis = (s: string): string => s.replaceAll("**", "").replaceAll("__", "")

/** One piece of a working: a number (a mark's index) or an operator or bracket. */
interface Token {
  mark: number // the operand's index in marks, or -1
  op: string // "+", "-", "*", "/", "(" or ")"; "" for a number
}

interface Found {
  result: number
  eq: Equation
  tokens: Token[]
}

/** The sums written out in text, given its marks in order, each with the index of its result. */
function equations(text: string, marks: MarkState[]): Found[] {
  const out: Found[] = []
  // "a op b = c": from each "=", read the working back from the number before it.
  for (let r = 1; r < marks.length; r++) {
    const gap = text.slice(marks[r - 1].end, marks[r].start)
    const m = equalsGapRe.exec(gap)
    if (!m) continue
    if (r + 1 < marks.length && operatorGapRe.test(text.slice(marks[r].end, marks[r + 1].start))) {
      continue // "… = $725 - $503 = $222": $725 starts more working, it is no result
    }
    let toks: Token[] = [{ mark: r - 1, op: "" }, ...closes(m[2]!)]
    let first = r - 1
    while (first > 0) {
      const g = operatorGapRe.exec(text.slice(marks[first - 1].end, marks[first].start))
      if (!g) break
      toks = [{ mark: first - 1, op: "" }, ...closes(g[2]!), { mark: -1, op: operator(g[3]!) }, ...opens(g[4]!), ...toks]
      first--
    }
    if (first === r - 1) continue // one number is not a working
    const { lead: before } = tail(text, marks[first].start)
    const lead = leadBrackets(openGapRe.exec(before)![1]!, toks)
    if (lead === undefined) continue
    toks = [...opens(lead), ...toks]
    const start = marks[first].start - lead.length
    const working = text.slice(start, marks[r - 1].end + gap.search(/[=＝]/u)).replace(/[ \t*]+$/u, "")
    out.push({ result: r, eq: newEquation(working, start), tokens: toks })
  }
  // "c (a op b)": a number, then its working in brackets.
  for (let r = 0; r + 2 < marks.length; r++) {
    if (!bracketOpenRe.test(text.slice(marks[r].end, marks[r + 1].start))) continue
    const toks: Token[] = [{ mark: r + 1, op: "" }]
    let last = r + 1
    while (last + 1 < marks.length) {
      const g = operatorGapRe.exec(text.slice(marks[last].end, marks[last + 1].start))
      if (!g || g[2] !== "" || g[4] !== "") break // brackets inside the brackets: left alone
      toks.push({ mark: -1, op: operator(g[3]!) }, { mark: last + 1, op: "" })
      last++
    }
    const end = bracketCloseRe.exec(text.slice(marks[last].end))
    if (last === r + 1 || !end) continue
    const start = marks[r + 1].start
    const working = text.slice(start, marks[last].end + end[1]!.length).trim()
    out.push({ result: r, eq: newEquation(working, start), tokens: toks })
  }
  for (const f of out) {
    f.eq.working = emphasis(f.eq.working) // "**$1,625** − **$198**"
    f.eq.operands = f.tokens.filter((t) => t.mark >= 0).map((t) => t.mark)
  }
  // Check them in the order they end, so a sum can use the result of one before it.
  return out.sort((a, b) => a.eq.end - b.eq.end)
}

function newEquation(working: string, start: number): Equation {
  return { working, start, end: start + working.length, operands: [], gives: 0, holds: false }
}

/** The operator a written mark stands for. */
function operator(s: string): string {
  switch (s.trim()) {
    case "+":
      return "+"
    case "×":
    case "x":
    case "*":
      return "*"
    case "/":
    case "÷":
      return "/"
  }
  return "-" // "-", "−", "–"
}

/** The bracket tokens a gap holds. */
const opens = (s: string): Token[] => brackets(s, "(")
const closes = (s: string): Token[] => brackets(s, ")")
const brackets = (s: string, b: string): Token[] => [...s].filter((c) => c === b).map(() => ({ mark: -1, op: b }))

/** Keeps of the brackets before a working's first number (lead) only those the working closes: in
 * "Total ($100 + $50 = $150)" the bracket holds the sentence, not the working. undefined when the
 * working's brackets don't balance. */
function leadBrackets(lead: string, body: Token[]): string | undefined {
  let depth = 0
  let lowest = 0
  for (const t of body) {
    if (t.op === "(") depth++
    if (t.op === ")") lowest = Math.min(lowest, --depth)
  }
  let need = -lowest
  if (depth + need !== 0 || lead.split("(").length - 1 < need) return undefined
  if (need === 0) return ""
  let at = lead.length
  for (; need > 0; need--) at = lead.lastIndexOf("(", at - 1)
  return lead.slice(at)
}

/** Does the working, with × and ÷ before + and −, and each number in the result's terms ("33p" is
 * £0.33 in a sum giving pounds). undefined for anything it can't work. */
function evaluate(toks: Token[], marks: MarkState[], result: Num): number | undefined {
  const nums: number[] = []
  const ops: string[] = []
  const prec = (op: string) => (op === "*" || op === "/" ? 2 : 1)
  const apply = (): boolean => {
    if (nums.length < 2 || ops.length === 0) return false
    const b = nums.pop()!
    let a = nums.pop()!
    switch (ops.pop()) {
      case "+":
        a += b
        break
      case "-":
        a -= b
        break
      case "*":
        a *= b
        break
      case "/":
        if (b === 0) return false
        a /= b
        break
      default:
        return false
    }
    nums.push(a)
    return true
  }
  for (const t of toks) {
    if (t.mark >= 0) {
      const v = operandValue(marks[t.mark], result)
      if (v === undefined) return undefined
      nums.push(v)
    } else if (t.op === "(") {
      ops.push("(")
    } else if (t.op === ")") {
      while (ops.length > 0 && ops[ops.length - 1] !== "(") if (!apply()) return undefined
      if (ops.length === 0) return undefined
      ops.pop()
    } else {
      while (ops.length > 0 && ops[ops.length - 1] !== "(" && prec(ops[ops.length - 1]!) >= prec(t.op)) {
        if (!apply()) return undefined
      }
      ops.push(t.op)
    }
  }
  while (ops.length > 0) if (!apply()) return undefined
  if (nums.length !== 1 || !Number.isFinite(nums[0])) return undefined
  return nums[0]
}

/** n's value in a sum whose result is result: pence become pounds in a sum giving pounds, and
 * pounds pence in one giving pence. Only plain numbers and money count. */
function operandValue(n: Num, result: Num): number | undefined {
  if (!sumKind(n)) return undefined
  if (n.kind === "money" && n.unit === "p" && result.kind === "money" && result.unit !== "p") return n.value / 100
  if (n.kind === "money" && n.unit !== "p" && result.kind === "money" && result.unit === "p") return n.value * 100
  return n.value
}

/** Whether n may take part in a written sum: a plain number or money, as a quantity, not hedged. */
function sumKind(n: Num): boolean {
  return (n.kind === "plain" || n.kind === "money") && n.role === "" && !n.approx
}

/** Step 8 on marks, whose confidence step 7 has given. */
export function checkEquations(text: string, marks: MarkState[]): MarkState[] {
  for (const f of equations(text, marks)) {
    const res = marks[f.result]
    if (!sumKind(res)) continue
    const gives = evaluate(f.tokens, marks, res)
    if (gives === undefined) continue
    if (!sameMeasure(f.eq.operands, marks, res)) continue // "2 bags ($50 + $50)": the brackets break the 2 down, they don't work it out
    const eq: Equation = { ...f.eq, gives, holds: compare(res, gives)[0] === "found" }
    const counts = countOperands(f.tokens, marks)
    const reset = { places: 0, weak_because: "" as const, confidence: "" as const, doubts: [], equation: eq }
    if (!eq.holds) {
      marks[f.result] = { ...res, ...reset, status: "miscalculated", match: undefined }
    } else if (res.status === "found") {
      marks[f.result] = { ...res, equation: eq }
    } else if (traces(marks, eq.operands, counts)) {
      marks[f.result] = confideSum({ ...res, ...reset, status: "derived", match: undefined }, marks, counts)
    } else {
      marks[f.result] = { ...res, equation: eq } // it adds up, but from a number that doesn't trace
    }
  }
  return marks
}

/** Whether a working and its result are both money or both not: a sum of money gives money, and
 * money times a count is money. */
function sameMeasure(idx: number[], marks: MarkState[], result: Num): boolean {
  return idx.some((i) => marks[i].kind === "money") === (result.kind === "money")
}

/** The numbers a working multiplies or divides by that may be counts the answer gives: whole numbers
 * with no unit, next to × or ÷ ("$146 × 3 passengers"). They need not trace. */
function countOperands(toks: Token[], marks: MarkState[]): Set<number> {
  const counts = new Set<number>()
  const ops = toks.filter((t) => t.op !== "(" && t.op !== ")").map((t) => t.op) // numbers ("") and operators, brackets left out
  toks.forEach((t, k) => {
    if (t.mark < 0) return
    const n = marks[t.mark]
    if (n.kind !== "plain" || n.unit !== "" || n.decimals !== 0 || n.value !== Math.trunc(n.value) || n.value <= 0) return
    const at = toks.slice(0, k).filter((u) => u.op !== "(" && u.op !== ")").length // where the number sits among ops
    if ((at > 0 && (ops[at - 1] === "*" || ops[at - 1] === "/")) || (at + 1 < ops.length && ops[at + 1] === "*")) counts.add(t.mark)
  })
  return counts
}

/** The mark that traces marks[i] to the tool result: marks[i] itself, or an earlier one with the same
 * amount, which marks[i] repeats ("Total: $1,327 … $1,625 - $1,327"); -1 for none. */
export function tracedBy(marks: MarkState[], i: number): number {
  const traced = (m: MarkState) => m.status === "found" || m.status === "weak" || m.status === "derived"
  if (traced(marks[i])) return i
  const n = marks[i]
  return marks.slice(0, i).findIndex((m) => traced(m) && m.kind === n.kind && m.unit === n.unit && m.value === n.value)
}

/** Whether every mark at idx traces to the tool result, counts aside. */
function traces(marks: MarkState[], idx: number[], counts: Set<number>): boolean {
  return idx.every((i) => counts.has(i) || tracedBy(marks, i) >= 0)
}
