// Step 2: settle numbers that two languages read differently. Port of decimal.go.
//
// "1,234" is one thousand two hundred and thirty-four in English and one point two three four in
// German; "1.234" is the reverse. A number with one comma or point followed by exactly three digits
// is read both ways (Num.other holds the second reading). Every other form says which mark is the
// decimal one: "1,5" (comma: a thousands group always has three digits), "1.234,56" (the later mark
// is decimal), "1,234,567" (a mark used twice groups thousands).
//
// settle then uses the numbers that show their mark beyond doubt to read the doubtful ones, unless
// Options.decimal names the mark. What it can't settle goes to step 4 with both readings.

import type { Num } from "./extract.ts"

/** The mark an answer uses for decimals, which decides how "1,234" and "1.234" are read.
 *  - "auto" learns the mark from the answer's numbers that can only be read one way ("1,5",
 *    "1.234,56", "1,234.56"). When those don't settle it, each number like "1,234" is read both
 *    ways and the reading a source gives is kept: a model may answer in a language nobody expected.
 *  - "point" and "comma" fix it. */
export type Decimal = "auto" | "point" | "comma"

/** The mark a number shows, beyond doubt, as its decimal one; "" for none, or one that could be
 * either ("1,234"). */
export type DecimalMark = "" | "." | ","

/** One way to read a number's digits: "1,234" as 1.234, or for a date like 07/01/2015, month first
 * (iso "2015-07-01"; see dates.ts). */
export interface Reading {
  value: number
  decimals: number
  decimal_comma: boolean
  /** For a date like 07/01/2015, the ISO form of its month-first reading (dates.ts); "" otherwise. */
  iso: string
}

/** Reads a number's digits, which may use a decimal point or comma and group thousands with
 * commas, points, apostrophes or no-break spaces. */
export function setDigits(n: Num, digits: string): void {
  const s = digits.replace(/['’ \u00a0\u202f]/gu, "")
  const commas = s.split(",").length - 1
  const points = s.split(".").length - 1
  const read = (decimal: "." | ","): Reading => {
    let t = s.replaceAll(decimal === "," ? "." : ",", "")
    const r: Reading = { value: 0, decimals: 0, decimal_comma: decimal === ",", iso: "" }
    const i = t.indexOf(decimal)
    if (i >= 0) {
      r.decimals = t.length - i - 1
      t = t.slice(0, i) + "." + t.slice(i + 1)
    }
    r.value = Number(t) || 0
    return r
  }
  // One mark with three digits after it and one to three before ("1,234", "1.234"): a thousands
  // group in one language, a decimal part in the other. Anything else says which mark is decimal.
  const oneGroup = (mark: string): boolean => {
    const i = s.indexOf(mark)
    return s.length - i - 1 === 3 && i >= 1 && i <= 3 && s[0] !== "0"
  }
  let r: Reading
  if (commas > 0 && points > 0) { // the later mark is the decimal one
    const comma = s.lastIndexOf(",") > s.lastIndexOf(".")
    r = read(comma ? "," : ".")
    n.shows = comma ? "," : "."
  } else if (commas > 1) { // 1,234,567 or 1,00,000
    r = read(".")
    n.shows = "."
  } else if (points > 1) { // 1.234.567
    r = read(",")
    n.shows = ","
  } else if ((commas === 1 && oneGroup(",")) || (points === 1 && oneGroup("."))) {
    r = read(".")
    n.other = read(",")
  } else if (commas === 1) {
    r = read(",")
    n.shows = ","
  } else if (points === 1) {
    r = read(".")
    n.shows = "."
  } else {
    r = read(".")
  }
  n.value = r.value
  n.decimals = r.decimals
  n.decimal_comma = r.decimal_comma
}

/** Reads a doubtful amount of money, "$1,000" or "€1.234", the one way it can be meant: no currency
 * numcheck reads has three decimal places (the Kuwaiti dinar has, so one added later may need this
 * checked), so the reading with three is dropped. The number then shows its decimal mark, which
 * settles other doubtful numbers in the answer. */
export function settleMoney(n: Num): void {
  if (n.kind !== "money" || !n.other) return
  if (n.decimals === 3) {
    n.value = n.other.value
    n.decimals = n.other.decimals
    n.decimal_comma = n.other.decimal_comma
  } else if (n.other.decimals !== 3) return
  n.other = undefined
  n.shows = n.decimal_comma ? "," : "."
}

/** n read the other way, for a number like "1,234". */
export function reading(n: Num, r: Reading): Num {
  return { ...n, other: undefined, value: r.value, decimals: r.decimals, decimal_comma: r.decimal_comma, iso: r.iso }
}

/** The reading n has: what other holds for the reading not used. */
export function readingNow(n: Num): Reading {
  return { value: n.value, decimals: n.decimals, decimal_comma: n.decimal_comma, iso: n.iso }
}

/** Reads each doubtful number ("1,234") one way when the decimal mark is known: from d, or else
 * from the numbers that show their mark beyond doubt, if they all agree. A number it can't settle
 * keeps other, and step 4 tries both readings. */
export function settle(ns: Num[], d: Decimal): Num[] {
  if (d === "auto") {
    const points = ns.filter((n) => n.shows === ".").length
    const commas = ns.filter((n) => n.shows === ",").length
    if (points > 0 && commas === 0) d = "point"
    else if (commas > 0 && points === 0) d = "comma"
  }
  return ns.map((n) => {
    if (!n.other || n.kind === "date") return n // a date's two readings are settled in dates.ts
    if (d === "point") return { ...n, other: undefined }
    if (d === "comma") return reading(n, n.other)
    return n
  })
}
