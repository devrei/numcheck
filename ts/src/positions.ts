// Step 1, continued: read positions, the numbers that mark a point on a scale everyone agreed on.
//
// A date or a time of day says where, not how much: 14:30 can be close to 14:35, but it can't be
// added to anything or multiplied. Such numbers get role "position", and their ISO 8601 form in iso
// ("2015-01-07", "16:00", "14:30:15"), whatever way they are written. Step 4 compares positions by
// that form: dates must be the same date, times the same minute (or second, when the answer shows
// seconds), or within TimeTolerance to be near (match.ts).
//
// The ISO 8601 forms read here, as tool results write them:
//   - a calendar date: 2015-01-07
//   - a date and time: 2015-01-07T16:00, 2015-01-07 16:00:30, with fractions of a second and an
//     offset ("Z", "+09:00") allowed. They give two positions, the date and the time of day, since
//     an answer says them apart ("on 7 January at 4 p.m."). The offset is kept in text but not
//     applied: times are compared as written.
//   - a time with seconds: 14:30:15, 9:05:30
// Times written other ways ("16:00", "4 p.m.", "16時") are read in extract.ts and get their ISO
// form here. Port of positions.go.

import { wordDates } from "./dates.ts"
import { boundary, type Num, newNum } from "./extract.ts"

/** Groups 1-3 the date; 4 the time (hour 5, minute 6, second 7), 8 the offset. */
const isoDateTimeRe =
  /(\d{4})-(\d{2})-(\d{2})(?:[T ]((\d{2}):(\d{2})(?::(\d{2})(?:[.,]\d+)?)?)(Z|[+-]\d{2}(?::?\d{2})?)?)?/dg
const secondsRe = /(\d{1,2}):(\d{2}):(\d{2})/dg

type Span = [start: number, end: number]

/** The ISO 8601 dates, date-times and times with seconds in text (digits already 0-9), and the
 * dates written in words (dates.ts). taken lists
 * the spans they cover, valid or not, so no other number is read inside them. */
export function isoPositions(text: string): { ns: Num[]; taken: Span[] } {
  const ns: Num[] = [], taken: Span[] = []
  for (const m of text.matchAll(isoDateTimeRe)) {
    const g = m.indices!
    const start = m.index
    let end = start + m[0].length
    const dateEnd = g[3]![1]
    let withTime = m[4] !== undefined
    if (withTime && !boundary(text, start, end) && boundary(text, start, dateEnd)) {
      end = dateEnd // "2015-01-07 16:00x" is not a date-time; read the date alone
      withTime = false
    }
    taken.push([start, end])
    if (!boundary(text, start, end)) continue
    const y = Number(m[1]), mo = Number(m[2]), d = Number(m[3])
    if (mo < 1 || mo > 12 || d < 1 || d > 31) continue
    ns.push(newNum(text, start, dateEnd, { kind: "date", role: "position", iso: `${pad(y, 4)}-${pad(mo)}-${pad(d)}` }))
    if (withTime) {
      const t = clockAt(text, g[5]![0], end, Number(m[5]), Number(m[6]), m[7] !== undefined, Number(m[7] ?? 0))
      if (t) ns.push(t)
    }
  }
  const dates = wordDates(text, taken) // "7 January 2015", "2015年1月7日" (dates.ts)
  ns.push(...dates.ns)
  taken.push(...dates.spans)
  for (const m of text.matchAll(secondsRe)) {
    const start = m.index, end = start + m[0].length
    if (inside(taken, start)) continue
    taken.push([start, end])
    if (!boundary(text, start, end)) continue
    const t = clockAt(text, start, end, Number(m[1]), Number(m[2]), true, Number(m[3]))
    if (t) ns.push(t)
  }
  return { ns, taken }
}

/** The time of day text[start:end], or undefined when the hour, minute or second is out of range. */
function clockAt(text: string, start: number, end: number, h: number, min: number, withSeconds: boolean, s: number): Num | undefined {
  if (h > 24 || min > 59 || s > 60 || h === 24 && (min > 0 || s > 0)) return undefined
  let iso = `${pad(h)}:${pad(min)}`
  if (withSeconds) iso += `:${pad(s)}`
  return newNum(text, start, end, { kind: "time", role: "position", value: h + min / 60 + s / 3600, iso })
}

/** Whether i falls within one of the spans. */
export const inside = (spans: Span[], i: number): boolean => spans.some(([s, e]) => i >= s && i < e)

const pad = (v: number, width = 2): string => String(v).padStart(width, "0")

/** Gives every date and time of day role "position" and, when it has none yet, its ISO 8601 form:
 * "4 p.m." is 16:00, "16時30分" 16:30. */
export function withPositions(ns: Num[]): void {
  for (const n of ns) {
    if (n.kind !== "time" && n.kind !== "date") continue
    n.role = "position"
    if (n.iso === "" && n.kind === "time") {
      const minutes = Math.round(n.value * 60) // as Go's math.Round: n.value is never negative here
      n.iso = `${pad(Math.floor(minutes / 60))}:${pad(minutes % 60)}`
    }
  }
}
