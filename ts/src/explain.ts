// Explanations in words of what was found for each number. Port of explain.go.

import type { Mark, Match } from "./check.ts"
import type { Kind } from "./extract.ts"
import { valueCode } from "./match.ts"
import { formatFixed, formatFloat, isDigit, round, trimSpace } from "./text.ts"

/** Says in words what was found for a number, for example:
 *
 *     42% near 41.27% (timing: shares.before, 0.4127 as a percentage)
 *     £0.47 derived: 1.43 kWh × 33p = £0.4719 (timing: per_use_kwh × price_p)
 *     £412 not found; closest £0.47 (timing: cost_p, 47.3 pence as pounds)
 *     3 weak: a single digit (timing: home) */
export function explain(m: Mark): string {
  const text = trimSpace(m.text)
  if (m.status === "miscalculated") return `${text} miscalculated: ${m.equation!.working} is ${gives(m)}`
  if (m.status === "derived" && m.equation) return `${text} derived: ${m.equation.working} = ${text} (worked out in the answer)`
  if (!m.match) return text + " not found"
  let where = m.match.source
  if (m.match.path) where += ": " + m.match.path
  if (m.ambiguous) where = "read as " + (m.kind === "date" ? m.iso : formatFloat(m.value)) + "; " + where // 07/01/2015 read as 2015-01-07
  if (m.words) where = "read as " + format({ kind: m.kind, decimals: 0 }, m.value) + "; " + where // "a third": 33%
  if (m.status === "derived") {
    for (const w of [m.match.with!, ...(m.match.more ?? [])]) {
      where += ` ${m.match.op} ` + (w.source !== m.match.source ? w.source + ": " + w.path : w.path)
    }
    return `${text} derived: ${m.match.working} = ${shown(m)} (${where})`
  }
  const r = rewritten(m.match)
  if (r !== "") where += ", " + r
  switch (m.status) {
    case "found":
      return `${text} found (${where})`
    case "weak": {
      const why = m.weak_because === "given by several values" ? `given by ${m.places} values` : m.weak_because
      return `${text} weak: ${why} (${where})`
    }
    case "near":
      return `${text} near ${shown(m)} (${where})`
  }
  return `${text} not found; closest ${shown(m)} (${where})`
}

/** What the sum the answer writes out for m comes to, written as the answer writes m: "$1,427" for
 * "$1,625 - $198 = $1,472". "" without an equation. */
export function gives(m: Mark): string {
  return m.equation ? groupedLike(m, format(m, m.equation.gives)) : ""
}

/** Groups the thousands of the number in s the way n's text does, if it does: "$1427" becomes
 * "$1,427" for an answer that writes "$1,472". */
function groupedLike(n: Mark, s: string): string {
  const sep = n.decimal_comma ? "." : ","
  if (!n.text.replace(new RegExp("\\" + sep + "+$"), "").includes(sep)) return s
  const m = /\d+/.exec(s)
  if (!m) return s
  const whole = m[0].replace(/\B(?=(\d{3})+$)/g, sep)
  return s.slice(0, m.index) + whole + s.slice(m.index + m[0].length)
}

/** The matched source value written the way the answer writes its number: "41.27%" for a source's
 * 0.4127 against "41%", "£0.4719" for a derived 47.19p. "" without a match. */
export function shown(m: Mark): string {
  if (!m.match) return ""
  if (m.kind === "date") return m.match.text ?? ""
  if (m.match.how === "as an identifier" || m.match.how === "the number in an identifier") return valueCode(m.match)
  return format(m, m.match.as)
}

/** How the source value was rewritten to compare it with the answer's number: "0.4127 as a
 * percentage", "-0.05 as a percentage, without its sign"; "" when it wasn't. */
export function rewritten(m: Match): string {
  const parts: string[] = []
  if (m.how) parts.push(m.how)
  if (m.unsigned) parts.push("without its sign")
  if (m.brackets) parts.push("written in brackets")
  return parts.length === 0 ? "" : bareText(m) + " " + parts.join(", ")
}

/** What format and sourceText need to know about a number or value. */
interface Written {
  kind: Kind
  unit?: string
  decimals: number
  decimal_comma?: boolean
  text?: string
}

/** A value as its source has it: "33p", "0.4127", "1.43 kWh". */
export function sourceText(v: { value: number; kind: Kind; unit?: string; text?: string }): string {
  if (v.text) return v.text
  if (v.kind === "share") return format({ kind: "plain", decimals: 2 }, v.value)
  return format({ kind: v.kind, unit: v.unit, decimals: 2 }, v.value)
}

/** A value as its source has it, without a unit: "47.3" in "47.3 pence as pounds", where the
 * conversion names the unit. */
export function bareText(v: { value: number; text?: string }): string {
  return v.text ? v.text : format({ kind: "plain", decimals: 2 }, v.value)
}

/** Writes v the way n is written, with two more decimals than n shows (at most 4). */
function format(n: Written, v: number): string {
  if (n.kind === "time") {
    const h = Math.floor(v)
    const pad = (x: number) => String(Math.trunc(x)).padStart(2, "0")
    return pad(h) + ":" + pad(round((v - h) * 60))
  }
  let s = formatFloat(v)
  const d = Math.min(n.decimals + 2, 4)
  if (s.includes(".") && s.length - s.indexOf(".") - 1 > d) {
    s = formatFixed(v, d).replace(/0+$/, "").replace(/\.$/, "")
  }
  if (n.decimal_comma) s = s.replace(".", ",")
  const unit = n.unit ?? ""
  if (n.kind === "percent") return s + "%"
  if (n.kind === "multiple") return s + "×"
  if (n.kind === "money" && unit === "p") return s + "p"
  if (n.kind === "money" && unitAfter(n)) return s + " " + unit
  if (n.kind === "money") return unit + s
  if (unit !== "") return s + " " + unit
  return s
}

/** Whether a number's currency follows it, as in "12,50 €". */
function unitAfter(n: Written): boolean {
  const t = trimSpace(n.text ?? "")
  return t !== "" && isDigit([...t][0])
}
