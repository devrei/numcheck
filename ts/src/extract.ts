// Step 1: find the numbers in a text, and record how each is written. Port of extract.go.

import { withNouns } from "./count.ts"
import { currencyAfter, currencyAfterPattern, currencyBefore, currencyBeforePattern } from "./currency.ts"
import type { DecimalMark, Reading } from "./decimal.ts"
import { setDigits, settleMoney } from "./decimal.ts"
import { timesUnit, timesWords, withoutOverlaps, wordNumbers } from "./fractions.ts"
import { listMarkers } from "./markdown.ts"
import { normalize } from "./normalize.ts"
import { mergeUnitParts, scaleOf, scalePattern } from "./scale.ts"
import type { Role } from "./identifiers.ts"
import { identifiers } from "./identifiers.ts"
import { inside, isoPositions, withPositions } from "./positions.ts"
import { inBrackets, withSigns } from "./sign.ts"
import { charAt, charBefore, isDigit, trimSpace, wordLetter } from "./text.ts"
import {
  afternoonBeforeRe, alternation, clockWords, contains, hedged, hoursNotClock, isClockWord, isPercentWord,
  percentBeforeRe, percentWords, tail,
} from "./words.ts"

/** How a number is written, which decides what it may be compared with.
 *  - "time": an hour of the day, "16:00", "4 p.m."; value is the hour, 0-24
 *  - "date": "2015-01-07"; compared as text, value is 0
 *  - "share": a fraction, 0-1, that an answer may write as a percentage; only in sources
 *  - "multiple": "twice as much", "3 times more", "2倍" (fractions.ts) */
export type Kind = "plain" | "percent" | "money" | "time" | "date" | "share" | "multiple"

/** One number found in a text (Number in Go). Field names are the Go library's JSON names. */
export interface Num {
  /** As written, with its symbol and unit. */
  text: string
  /** Positions in the text, in UTF-16 units (the Go library gives bytes). */
  start: number
  end: number
  value: number
  /** Digits shown after the decimal mark: 1.43 has 2. */
  decimals: number
  kind: Kind
  /** "identifier" for a code like "A-1043" (identifiers.ts), "position" for a date or time
   * (positions.ts); "" for a quantity. */
  role: Role
  /** A position's ISO 8601 form: "2015-01-07", "16:00", "14:30:15"; "" otherwise. */
  iso: string
  /** "£", "€", "p", "kWh", ...; "" for none. */
  unit: string
  /** "about", "roughly", "~" just before it; always for fractions in words. */
  approx: boolean
  /** Written with a sign: "-5%", "+5%", "minus 3" (sign.ts); value carries it. */
  signed: boolean
  /** Money in round brackets, as accounts write a loss: "(£12)"; value stays positive (sign.ts). */
  brackets: boolean
  /** Written in words or parts ("a third", "twice", "3分の1"); value is what they mean. */
  words: boolean
  /** Read with a decimal comma, "1,5" or "1.234,56". */
  decimal_comma: boolean
  /** The large-number word or unit written after the digits: 1e6 for "1.5 million", 1e4 for "3.5만"
   * (scale.ts); 0 for none. value already includes it; rounding is to the last digit times scale. */
  scale: number
  /** The other way to read a number like "1,234" or "1.234", which English and German read
   * differently. value holds the English reading; check decides which one the answer means. */
  other?: Reading

  /** The decimal mark the number shows beyond doubt, if any. Not part of the public result. */
  shows: DecimalMark
  /** For a date in numbers, the order it shows beyond doubt (dates.ts); "" if none. Not public. */
  dateOrder: "" | "day" | "month"
  /** scale comes from a Chinese, Japanese or Korean unit, so smaller parts may follow. Not public. */
  cjkUnit: boolean
  /** For a plain whole number, the words after it, lower case: "passengers" (count.ts). Not public. */
  nouns: [string, string]
}

/** A number at text[start:end], with every other field at its zero value unless given. */
export function newNum(text: string, start: number, end: number, fields: Partial<Num> = {}): Num {
  return {
    text: text.slice(start, end), start, end, value: 0, decimals: 0, kind: "plain", role: "", iso: "", unit: "",
    approx: false, signed: false, brackets: false, words: false, decimal_comma: false, scale: 0,
    shows: "", dateOrder: "", cjkUnit: false, nouns: ["", ""], ...fields,
  }
}

/** Space that may sit between a number and its unit, including the no-break spaces models write. */
const sp = "[ \\u{00A0}\\u{202F}]?"

/** Digits, in the order they are tried:
 *   - Indian grouping: 1,00,000
 *   - groups of three split by plain spaces, only where that can't be two numbers: two or more
 *     groups (1 234 567), one group before a decimal comma (1 234,5), or one group starting with
 *     0, which can't start a number of its own (5 000). "3 120" stays two numbers.
 *   - groups of three split by , . ' ’ or a no-break space, with an optional decimal part:
 *     1,234.56, 1.234,56, 1 234,56 (no-break), 1'234.56
 *   - plain digits with an optional decimal part after a point or comma: 1.5, 1,5 */
const digits =
  "\\d{1,2}(?:,\\d{2})+,\\d{3}" +
  "|\\d{1,3}(?: \\d{3}){2,}(?:[.,]\\d+)?|\\d{1,3} \\d{3},\\d+|\\d{1,3} 0\\d{2}" +
  "|\\d{1,3}(?:[,.'’\\u{00A0}\\u{202F}]\\d{3})+(?:[.,]\\d+)?" +
  "|\\d+(?:[.,]\\d+)?"

/** Matches nothing; it stands in for a group a reading leaves out, so every reading has the same
 * groups. */
const never = "[^\\s\\S]"

/** The regular expression for one number, with or without the scale and unit groups. */
function numPattern(withScale: boolean, withUnit: boolean): string {
  const scale = withScale ? scalePattern : never
  const unit = !withUnit ? never :
    "%|" + alternation(percentWords) + "|" + alternation(clockWords) +
    "|a\\.m\\.|p\\.m\\.|A\\.M\\.|P\\.M\\.|am\\b|pm\\b|AM\\b|PM\\b|kWh\\b|Wh\\b|kW\\b|W\\b|pence\\b|p\\b|" + currencyAfterPattern +
    "|倍|배|×|x\\b|-?fach\\b|割|成|-?" + alternation(timesWords) // multiples and tenths (fractions.ts)
  return "(?:(?<cur>" + currencyBeforePattern + sp + ")|(?<pct>%))?" + // currency or percent before
    "(?<num>" + digits + ")" +
    "(?:[:h](?<min>\\d{2}))?" + // minutes: "16:00", French "16h30"
    "(?:" + sp + "(?<scale>" + scale + "))?" + // "million", "lakh", "만" (scale.ts)
    "(?:" + sp + "(?<unit>" + unit + "))?" // percent, clock, energy, currency (currency.ts)
}

const numRe = new RegExp(numPattern(true, true), "gu")
/** Tries numbers at a position in this order: with a scale word and a unit, without the scale word,
 * without either. The first whose end stands on its own is kept: in "299 Kč" the scale word "k"
 * would run into "č", so the number is read again, as 299 in Kč. */
const readingsAt = [
  new RegExp("^" + numPattern(true, true), "du"),
  new RegExp("^" + numPattern(false, true), "du"),
  new RegExp("^" + numPattern(false, false), "du"),
]
/** A range dash between two numbers: "4-7 p.m.", "4‑7" (U+2011), "4–7". */
const rangeRe = new RegExp("^" + sp + "[-\\u{2010}\\u{2011}\\u{2013}\\u{2014}]" + sp + "$", "u")

type Group = "cur" | "pct" | "num" | "min" | "scale" | "unit"
/** A number's match: where it starts and ends, and where each group does (undefined if unused). */
interface NumMatch {
  start: number
  end: number
  groups: Record<Group, [number, number] | undefined>
}

/** Finds the numbers in text, in order. A number like "1,234" that could be read two ways is given
 * in its English reading, with the other in other; see check. Digits of any script count
 * (normalize.ts); start, end and text refer to text as given. */
export function extractNumbers(text: string): Num[] {
  const norm = normalize(text)
  return extractASCII(norm.text).map((n) => {
    const start = norm.from[n.start]
    const end = norm.from[n.end]
    return { ...n, start, end, text: text.slice(start, end) }
  })
}

/** Finds the numbers in a text whose digits are already 0-9. */
function extractASCII(text: string): Num[] {
  // "2015-01-07", "2015-01-07T16:00:00Z", "14:30:15" (positions.ts)
  let { ns: out, taken } = isoPositions(text)
  taken.push(...listMarkers(text)) // "1." "2." in a numbered list (markdown.ts)

  for (const found of text.matchAll(numRe)) {
    const m = readingAt(text, found.index)
    if (!m || inside(taken, m.start)) continue
    const { start, end } = m
    const n = newNum(text, start, end)
    setDigits(n, sub(text, m, "num"))

    const cur = trimSpace(sub(text, m, "cur"))
    const pct = sub(text, m, "pct")
    const minutes = sub(text, m, "min")
    const unit = sub(text, m, "unit")
    const { lead } = tail(text, start) // where words before the number are looked for
    if (timesUnit(n, unit, text.slice(end))) { // "2倍", "3 times more", "3割"
      const money = cur !== "" && n.kind !== "percent" // "$100 times the number of passengers": an amount, not a multiple
      if (money) {
        n.kind = "money"
        n.unit = currencyBefore[cur]
      }
      if (money || (n.kind !== "multiple" && contains(timesWords, unit))) {
        // "3 times a week" counts; the number is just the 3
        n.end = start + text.slice(start, m.groups.unit![0]).replace(/[ \u00a0]+$/u, "").length
        n.text = text.slice(start, n.end)
      }
    } else if (cur !== "") {
      n.kind = "money"
      n.unit = currencyBefore[cur]
    } else if (pct !== "" || unit === "%" || isPercentWord(unit) || percentBeforeRe.test(lead)) {
      n.kind = "percent"
    } else if (isClockWord(unit) && hoursNotClock(unit, text.slice(end))) {
      n.unit = "h" // "3시간": three hours, not three o'clock
    } else if (isClockWord(unit)) {
      n.kind = "time"
      if (afternoonBeforeRe.test(lead)) n.value = clockHour(n.value, "p.m.") // "오후 4시"
    } else if (unit === "p" || unit === "pence") {
      n.kind = "money"
      n.unit = "p"
    } else if (currencyAfter[unit]) {
      n.kind = "money"
      n.unit = currencyAfter[unit]
    } else if (isClock(unit)) {
      n.kind = "time"
      n.value = clockHour(n.value, unit)
    } else if (minutes !== "") {
      n.kind = "time"
    } else if (unit !== "") {
      n.unit = unit
    }
    settleMoney(n) // "$1,000" is not $1.000
    const word = sub(text, m, "scale")
    if (word !== "") {
      const { factor, cjk } = scaleOf(word, n.kind === "money")
      if (factor > 0) {
        n.value *= factor
        n.scale = factor
        n.cjkUnit = cjk
        if (n.other) n.other.value *= factor
      } else if (n.unit === "") {
        n.unit = trimSpace(word) // "5 m": metres, not millions
      }
    }
    if (minutes !== "" && n.kind === "time") {
      n.value += Number(minutes) / 60
      n.other = undefined
    }
    n.approx = hedged(lead, text.slice(end))
    out.push(n)
  }

  out = withoutOverlaps(out, wordNumbers(text)) // "a third", "twice as", "3分の1"
  out.sort((a, b) => a.start - b.start) // stable, as Go's SortStableFunc
  out = joinSpaceGroup(text, out)
  shareRanges(text, out)
  out = withSigns(text, mergeUnitParts(text, out)) // "-5%", "minus 3" (sign.ts)
  inBrackets(text, out) // "(£12)" (sign.ts)
  withPositions(out) // dates and times: role "position", ISO form
  withNouns(text, out) // "2 passengers" (count.ts)
  return identifiers(text, out) // "A-1043", "#1043" (identifiers.ts)
}

/** Reads the number starting at start, trying readingsAt in order, and returns the first match
 * whose ends stand on their own (see boundary), with positions in text; undefined if none. */
function readingAt(text: string, start: number): NumMatch | undefined {
  for (const re of readingsAt) {
    const m = re.exec(text.slice(start))
    if (!m) continue
    const at = (g: Group): [number, number] | undefined => {
      const span = m.indices!.groups![g]
      return span ? [span[0] + start, span[1] + start] : undefined
    }
    const match: NumMatch = {
      start,
      end: start + m[0].length,
      groups: { cur: at("cur"), pct: at("pct"), num: at("num"), min: at("min"), scale: at("scale"), unit: at("unit") },
    }
    const g = match.groups
    let end = g.num![1] // where the number's last part ends, for the boundary check
    if (g.min) end = g.min[1]
    if (g.scale) {
      end = g.scale[1]
      if (scaleOf(text.slice(g.scale[0], g.scale[1]), false).cjk) {
        // A Chinese, Japanese or Korean unit ends a part, and the next part may follow at once
        // ("1億2000万円"), so only the start is checked.
        end = text.length
      }
    }
    if (g.unit) end = match.end
    if (boundary(text, match.start, end)) return match
  }
  return undefined
}

/** Joins a number written with one plain space between thousands when a unit or currency follows:
 * "1 500 ₽" is 1500 roubles, as Russian, Polish and French often write it. Without a unit
 * ("3 120") the two stay apart: they may well be two numbers. */
function joinSpaceGroup(text: string, ns: Num[]): Num[] {
  const out: Num[] = []
  for (const n of ns) {
    const a = out[out.length - 1]
    if (a && text.slice(a.end, n.start) === " " && a.kind === "plain" && a.unit === "" && !a.other &&
      onlyDigits(a.text, 1, 3) && leadingDigits(n.text) === 3 && n.scale === 0 && !n.other &&
      (n.kind === "money" || n.kind === "percent" || n.unit !== "")) {
      n.value += a.value * 1000
      n.start = a.start
      n.text = text.slice(a.start, n.end)
      n.approx = n.approx || a.approx
      out[out.length - 1] = n
      continue
    }
    out.push(n)
  }
  return out
}

/** Whether s is between min and max ASCII digits and nothing else. */
const onlyDigits = (s: string, min: number, max: number): boolean =>
  s.length >= min && s.length <= max && leadingDigits(s) === s.length

/** How many ASCII digits s starts with. */
function leadingDigits(s: string): number {
  let i = 0
  while (i < s.length && s[i] >= "0" && s[i] <= "9") i++
  return i
}

/** Gives the first number of a range the second one's kind: in "4-7 p.m." the 4 is also p.m., and
 * in "30-40%" the 30 is also a percentage. "about" before a range covers both ends. */
function shareRanges(text: string, ns: Num[]): void {
  for (let i = 0; i + 1 < ns.length; i++) {
    const a = ns[i]
    const b = ns[i + 1]
    if (a.kind !== "plain" || a.unit !== "" || !rangeRe.test(text.slice(a.end, b.start))) continue
    if (b.kind === "time") {
      const u = clockUnit(b.text)
      if (u !== "") {
        a.kind = "time"
        a.value = clockHour(a.value, u)
      } else if (b.text.includes(":")) {
        a.kind = "time"
      }
    } else if (b.kind === "percent" || (b.kind === "money" && (b.unit === "p" || isDigit(charAt(trimSpace(b.text), 0))))) {
      // "2–5 €", "10-15p" share the currency; before the number it would be written twice,
      // "$2–$500" or "$2–500", so "Option 2 - $500" is no range.
      a.kind = b.kind
      a.unit = b.unit
    } else if (b.kind === "plain") {
      a.unit = b.unit
    }
    b.approx = b.approx || a.approx
  }
}

/** Whether unit marks a time of day: "a.m.", "pm", "PM" (lower or upper case). */
const isClock = (unit: string): boolean => ["a.m.", "p.m.", "am", "pm"].includes(unit.toLowerCase())

const clockUnit = (s: string): string => ["a.m.", "p.m.", "am", "pm"].find((u) => s.toLowerCase().endsWith(u)) ?? ""

/** 4 p.m. is 16, and 12 a.m. is 0. */
function clockHour(h: number, unit: string): number {
  const pm = unit.toLowerCase().startsWith("p")
  if (pm && h < 12) return h + 12
  if (!pm && h === 12) return 0
  return h
}

/** Whether text[start:end] stands on its own rather than inside a word or a longer code: "A4",
 * "x2", "v1.2.3" and "2015-01" are not numbers here. */
export function boundary(text: string, start: number, end: number): boolean {
  if (start > 0) {
    const c = charBefore(text, start)
    if (wordLetter(c) || isDigit(c) || c === "." || c === "_") return false
  }
  if (end < text.length) {
    const c = charAt(text, end)
    if (wordLetter(c) || isDigit(c) || c === "_") return false
    if (c === "." && end + 1 < text.length && isDigit(charAt(text, end + 1))) return false
  }
  return true
}

/** The text a group matched, or "". */
function sub(text: string, m: NumMatch, g: Group): string {
  const span = m.groups[g]
  return span ? text.slice(span[0], span[1]) : ""
}
