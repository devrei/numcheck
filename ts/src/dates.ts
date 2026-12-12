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
//   - A Thai date gives its year in the Buddhist era, 543 years ahead: 7 มกราคม 2558 is 2015-01-07.
//   - 2015年1月7日, 1月7日 (Chinese and Japanese) and 2015년 1월 7일, 1월 7일 (Korean).
//
// A date without a year gets ISO 8601's form for one, "--01-07" (as vCard, RFC 6350, writes it),
// and matches that day in any year.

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
  return [
    year + gap + month + gap + day + "\\.?", // Hungarian "2015. január 7."
    year + gap + day + gap + month, // Kazakh "2015 ж. 7 қаңтар"
    day + gap + month + "(?:" + gap + year + ")?",
    month + gap + day + "(?:" + gap + year + ")?",
  ].map((p) => new RegExp(p, "du"))
})()

/** Year, month, day with 年月日 (Chinese and Japanese; 号 and 號 for the day in Chinese) or 년월일 (Korean). */
const cjkDateRe = /(?:(\d{4}) ?年 ?)?(\d{1,2}) ?月 ?(\d{1,2}) ?[日号號]|(?:(\d{4}) ?년 ?)?(\d{1,2}) ?월 ?(\d{1,2}) ?일/gu

const thai = /\p{Script=Thai}/u

/** The dates in text written with month names or date marks, skipping any that start inside
 * taken, with the spans they cover. */
export function wordDates(text: string, taken: Span[]): { ns: Num[]; spans: Span[] } {
  const ns: Num[] = [], spans: Span[] = []
  for (let pos = 0; pos < text.length;) {
    // The date that starts first, in whichever order; the longest when two start together.
    let best: Num | undefined
    for (const re of wordDateRes) {
      const n = nextWordDate(text, pos, re, taken)
      if (n && (!best || n.start < best.start || n.start === best.start && n.end > best.end)) best = n
    }
    if (!best) break
    ns.push(best)
    spans.push([best.start, best.end])
    pos = best.end
  }
  for (const m of text.matchAll(cjkDateRe)) {
    const start = m.index, end = start + m[0].length
    if (inside(taken, start) || !boundary(text, start, end)) continue
    const g = m[5] !== undefined ? 4 : 1 // Korean, or Chinese and Japanese
    const n = dateAt(text, start, end, Number(m[g] ?? 0), Number(m[g + 1]), Number(m[g + 2]))
    if (n) {
      ns.push(n)
      spans.push([start, end])
    }
  }
  return { ns, spans }
}

/** The first date re reads in text from pos on, outside taken. A match that is no date ("Room 7",
 * whose month word is no month) doesn't end the search: the next one may start inside it ("Room 7
 * January 2015"). */
function nextWordDate(text: string, pos: number, re: RegExp, taken: Span[]): Num | undefined {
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

/** A match of a date pattern read as a date: undefined when it stands inside a word or code, its
 * month word is no month name (or an abbreviation without a year), or there is no such day. */
function wordDate(text: string, start: number, end: number, m: RegExpExecArray): Num | undefined {
  if (!boundary(text, start, end)) return undefined
  const g = m.groups!
  let y = Number(g.year ?? 0)
  const d = Number(g.day)
  const name = lower(g.month).replace(/\.+$/, "")
  let mo = monthNames.get(name) ?? 0
  if (mo === 0 && y > 0) mo = monthAbbreviations.get(name) ?? 0 // an abbreviation only with a year
  if (thai.test(charAt(name, 0)) && y >= 2400) y -= 543 // the Buddhist era
  return dateAt(text, start, end, y, mo, d)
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
