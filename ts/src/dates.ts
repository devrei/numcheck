// Step 1, continued: read dates written with a month name, or with the year, month and day marks
// of Chinese, Japanese and Korean, into their ISO 8601 form (positions.ts). Port of dates.go.
//
//   - A day and a month name, in either order, with an optional year: "7 January 2015", "January 7,
//     2015", "7th of January", "7. Januar 2015", "7 de enero de 2015", "7 января 2015 г.",
//     "7 בינואר 2015" (Hebrew writes "in" before the month), Tagalog "Enero 7, 2015" and
//     "ika-7 ng Enero", and with the year first: Hungarian "2015. január 7.", Kazakh "2015 ж. 7
//     қаңтар". Month names come from Unicode CLDR for every language numcheck reads
//     (months-cldr.ts). An abbreviation counts only with a year ("Dec 5, 2025"), since many are
//     words too: "set 5 timers", "out 3 times".
//   - A range of days in one month gives two dates, as CLDR's interval formats write it: "May
//     28-29, 2024" is 2024-05-28 and 2024-05-29, and so is "28–29 May 2024".
//   - A Thai date gives its year in the Buddhist era, 543 years ahead: 7 มกราคม 2558 is 2015-01-07.
//   - 2015年1月7日, 1月7日 (Chinese and Japanese) and 2015년 1월 7일, 1월 7일 (Korean), with Japanese
//     era years (令和7年 is 2025, 平成27年 2015, 元年 the first year) and Taiwan's (民國104年 is 2015).
//   - Dates in numbers, with a four-digit year: year first is year, month, day (2015/01/07, Korean
//     "2015. 1. 7."); dots after the day are day first (07.01.2015, as German, Russian and others
//     write it); with / or -, a part over 12 says which comes first (25/03/2015, 03/25/2015).
//     Otherwise (07/01/2015) the date is 7 January in most of the world and 1 July in the US, so it
//     has both readings, as "1,234" has (decimal.ts). settleDates reads them all one way when
//     options.dateOrder says which, or when the answer's other dates agree; failing that, step 4
//     keeps the reading a source gives.
//
// A date without a year gets ISO 8601's form for one, "--01-07" (as vCard, RFC 6350, writes it),
// and matches that day in any year.

import { reading } from "./decimal.ts"
import { boundary, type Num, newNum } from "./extract.ts"
import { monthAbbreviations, monthNames } from "./months-cldr.ts"
import { inside } from "./positions.ts"
import { charAt, quoteWord } from "./text.ts"

type Span = [start: number, end: number]

/** The patterns for a date in each order: year, month, day; year, day, month; day, month, year;
 * month, day, year. The month is any word, looked up in the CLDR tables afterwards: a pattern
 * listing all 750 names would be slow. A word may hold abbreviation marks (Thai ก.ค., Hebrew ינו׳,
 * Hindi जन॰); Vietnamese writes months as "tháng 1". */
const wordDateRes: RegExp[] = (() => {
  const month = "ב?(?<month>(?:" + quoteWord("tháng", true) + "|" + quoteWord("thg", true) +
    ")[ \\u{00A0}]\\d{1,2}|[\\p{L}\\p{M}][\\p{L}\\p{M}.׳॰]*)" // ב: Hebrew "in"
  const day = "(?:ika-?)?(?<day>\\d{1,2})(?:st|nd|rd|th|er|º|°)?" // ika-: Tagalog ordinal
  const year = "(?:(?:พ\\.ศ\\.|ค\\.ศ\\.)[ \\u{00A0}]*)?(?<year>\\d{4})(?: ?ж\\.)?" // Thai era; Kazakh "year"
  const gap = "[ \\u{00A0}]*[,.\\-/]?[ \\u{00A0}]*(?:(?:de|del|of|ng|năm|жылғы)[ \\u{00A0}]+)?" // "7 de enero"
  // A range of days in one month, as CLDR's interval formats write it: "May 28–29, 2024".
  const day2 = "[ \\u{00A0}]*[-\\u{2013}\\u{2014}][ \\u{00A0}]*(?<day2>\\d{1,2})(?:st|nd|rd|th|er|º|°)?"
  return [
    year + gap + month + gap + day + "\\.?", // Hungarian "2015. január 7."
    year + gap + day + gap + month, // Kazakh "2015 ж. 7 қаңтар"
    day + gap + month + "(?:" + gap + year + ")?",
    month + gap + day + "(?:" + gap + year + ")?",
    day + day2 + gap + month + "(?:" + gap + year + ")?", // "28–29 May 2024"
    month + gap + day + day2 + "(?:" + gap + year + ")?", // "May 28-29, 2024"
  ].map((p) => new RegExp(p, "du"))
})()

/** Year, month, day with 年月日 (Chinese and Japanese; 号 and 號 for the day in Chinese) or 년월일
 * (Korean). The year may count from an era: 令和7年. */
const cjkDateRe =
  /(?:(?:(?<year>\d{4})|(?<era>令和|平成|昭和|大正|明治|民國|民国) ?(?<eraYear>\d{1,3}|元)) ?年 ?)?(?<month>\d{1,2}) ?月 ?(?<day>\d{1,2}) ?[日号號]/gu
const koDateRe = /(?:(?<year>\d{4}) ?년 ?)?(?<month>\d{1,2}) ?월 ?(?<day>\d{1,2}) ?일/gu

/** A day and month in either order, then a four-digit year; the separators must match (checked in
 * numericDate). ymdDateRe: a year first. */
const numericDateRe = /(?<a>\d{1,2})(?<sep1>[/.\-])(?<b>\d{1,2})(?<sep2>[/.\-])(?<year>\d{4})/gu
const ymdDateRe = /(?<year>\d{4})(?<sep1>[/.\-]) ?(?<month>\d{1,2})(?<sep2>[/.\-]) ?(?<day>\d{1,2})\.?/gu

const thai = /\p{Script=Thai}/u

/** The dates in text written with month names or date marks, skipping any that start inside
 * taken, with the spans they cover. */
export function wordDates(text: string, taken: Span[]): { ns: Num[]; spans: Span[] } {
  const ns: Num[] = [], spans: Span[] = []
  for (let pos = 0; pos < text.length;) {
    // The date that starts first, in whichever order; the longest when two start together. A
    // range gives two dates.
    let best: Num[] | undefined
    for (const re of wordDateRes) {
      const d = nextWordDate(text, pos, re, taken)
      if (d && (!best || d[0].start < best[0].start ||
        d[0].start === best[0].start && d[d.length - 1].end > best[best.length - 1].end)) best = d
    }
    if (!best) break
    const start = best[0].start, end = best[best.length - 1].end
    ns.push(...best)
    spans.push([start, end])
    pos = end
  }
  for (const re of [cjkDateRe, koDateRe]) {
    for (const m of text.matchAll(re)) {
      const start = m.index, end = start + m[0].length
      if (inside(taken, start) || !boundary(text, start, end)) continue
      const g = m.groups!
      let y = Number(g.year ?? 0)
      if (g.era !== undefined) {
        y = eraStart[g.era] + (g.eraYear === "元" ? 1 : Number(g.eraYear)) // 元年: the era's first year
      }
      const n = dateAt(text, start, end, y, Number(g.month), Number(g.day))
      if (n) {
        ns.push(n)
        spans.push([start, end])
      }
    }
  }
  for (const re of [ymdDateRe, numericDateRe]) {
    for (const m of text.matchAll(re)) {
      const start = m.index, end = start + m[0].length
      if (inside(taken, start) || inside(spans, start) || !boundary(text, start, end)) continue
      const n = numericDate(text, start, end, m.groups!, re === ymdDateRe)
      if (n) {
        ns.push(n)
        spans.push([start, end])
      }
    }
  }
  return { ns, spans }
}

/** The first date re reads in text from pos on, outside taken: one date, or two for a range. A
 * match that is no date ("Room 7", whose month word is no month) doesn't end the search: the next
 * one may start inside it ("Room 7 January 2015"). */
function nextWordDate(text: string, pos: number, re: RegExp, taken: Span[]): Num[] | undefined {
  while (pos < text.length) {
    const m = re.exec(text.slice(pos))
    if (!m) return undefined
    const start = pos + m.index, end = start + m[0].length
    const n = wordDate(text, start, end, m)
    if (n && !inside(taken, start)) return n
    pos = start + charAt(text, start).length
  }
  return undefined
}

/** A match of a date pattern read as a date, or two for a range: undefined when it stands inside a
 * word or code, its month word is no month name (or an abbreviation without a year), or there is
 * no such day. A range's first date is written up to its first day ("May 28" of "May 28-29,
 * 2024"), its second from its second day ("29, 2024"); the second day must come after the first. */
function wordDate(text: string, start: number, end: number, m: RegExpExecArray): Num[] | undefined {
  if (!boundary(text, start, end)) return undefined
  const g = m.groups!
  let y = Number(g.year ?? 0)
  const d = Number(g.day)
  const name = lower(g.month).replace(/\.+$/, "")
  let mo = monthNames.get(name) ?? 0
  if (mo === 0 && y > 0) mo = monthAbbreviations.get(name) ?? 0 // an abbreviation only with a year
  if (thai.test(charAt(name, 0)) && y >= 2400) y -= 543 // the Buddhist era
  if (g.day2 === undefined) {
    const n = dateAt(text, start, end, y, mo, d)
    return n && [n]
  }
  const d2 = Number(g.day2)
  const offset = start - m.index // m was matched in a slice of text
  const first = dateAt(text, start, offset + m.indices!.groups!.day![1], y, mo, d)
  const second = dateAt(text, offset + m.indices!.groups!.day2![0], end, y, mo, d2)
  if (!first || !second || d2 <= d) return undefined
  return [first, second]
}

/** The year before each era's first: 令和1年 is 2019. 民國 counts from the Republic of China's
 * founding in 1912, the way Taiwan writes years. */
const eraStart: Record<string, number> = {
  令和: 2018, 平成: 1988, 昭和: 1925, 大正: 1911, 明治: 1867,
  民國: 1911, 民国: 1911,
}

/** A match of ymdDateRe or numericDateRe read as a date: undefined when its separators differ or no
 * reading gives a real day. A day-and-month date that could be read both ways keeps the
 * month-first reading in other. */
function numericDate(text: string, start: number, end: number, g: Record<string, string>, yearFirst: boolean): Num | undefined {
  if (g.sep1 !== g.sep2) return undefined
  const y = Number(g.year)
  if (yearFirst) return dateAt(text, start, end, y, Number(g.month), Number(g.day))
  const a = Number(g.a), b = Number(g.b)
  const dayFirst = dateAt(text, start, end, y, b, a)
  const monthFirst = dateAt(text, start, end, y, a, b)
  if (g.sep1 === ".") return dayFirst && { ...dayFirst, dateOrder: "day" } // 07.01.2015: dots are written day first
  if (dayFirst && monthFirst && a !== b) {
    return { ...dayFirst, other: { value: 0, decimals: 0, decimal_comma: false, iso: monthFirst.iso } }
  }
  if (dayFirst) return monthFirst ? dayFirst : { ...dayFirst, dateOrder: "day" } // 25/03/2015
  if (monthFirst) return { ...monthFirst, dateOrder: "month" } // 03/25/2015
  return undefined
}

/** Which comes first in a date like 07/01/2015. "auto" learns it from the answer's dates that can
 * only be read one way (25/03/2015, 07.01.2015, 03/25/2015); when those don't settle it, each date
 * is read both ways and the reading a source gives is kept. */
export type DateOrder = "auto" | "day" | "month"

/** Reads each date like 07/01/2015 one way when the order is known: from order, or else from the
 * dates that show it beyond doubt, if they all agree. A date it can't settle keeps other, and step 4
 * tries both readings. */
export function settleDates(ns: Num[], order: DateOrder): Num[] {
  if (order === "auto") {
    const day = ns.filter((n) => n.dateOrder === "day").length
    const month = ns.filter((n) => n.dateOrder === "month").length
    if (day > 0 && month === 0) order = "day"
    else if (month > 0 && day === 0) order = "month"
  }
  return ns.map((n) => {
    if (n.kind !== "date" || !n.other) return n
    if (order === "day") return { ...n, other: undefined }
    if (order === "month") return reading(n, n.other)
    return n
  })
}

/** s in lower case as Go's strings.ToLower writes it: İ becomes i, not i with a dot above. */
const lower = (s: string): string => s.toLowerCase().replaceAll("i\u0307", "i")

/** The date text[start:end], or undefined when there is no such day: month 0 (no month name read),
 * day 31 in a 30-day month, 29 February outside a leap year. Year 0 means none was written. */
function dateAt(text: string, start: number, end: number, y: number, mo: number, d: number): Num | undefined {
  if (mo < 1 || mo > 12 || d < 1 || d > daysIn(y, mo)) return undefined
  const iso = y > 0 ? `${pad(y, 4)}-${pad(mo)}-${pad(d)}` : `--${pad(mo)}-${pad(d)}`
  return newNum(text, start, end, { kind: "date", role: "position", iso })
}

/** The number of days in a month; February has 29 when no year is given. */
function daysIn(y: number, mo: number): number {
  if (mo === 2) return y === 0 || y % 4 === 0 && (y % 100 !== 0 || y % 400 === 0) ? 29 : 28
  return [4, 6, 9, 11].includes(mo) ? 30 : 31
}

const pad = (v: number, width = 2): string => String(v).padStart(width, "0")
