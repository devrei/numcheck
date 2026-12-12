// What Go's encoding/json does for the Go library's result types: fields in the same order, empty
// optional fields left out (Go's omitempty), private fields dropped. So JSON.stringify(check(...))
// reads like the Go command's -json output; only start and end differ (UTF-16 units, not bytes).

import type { Mark, MarkState, Match, MatchState, ValueJSON } from "./check.ts"
import type { Reading } from "./decimal.ts"
import type { Num } from "./extract.ts"
import type { Value } from "./source.ts"

/** A number found in a text, as the Go library writes it in JSON. */
export type NumberJSON = Omit<Mark, "status" | "match" | "ambiguous" | "places" | "weak_because" | "confidence" | "doubts" | "equation">

/** Sets o[key] to v unless v is empty: "", false, 0 or undefined. */
function put<T extends object, K extends keyof T>(o: T, key: K, v: T[K] | "" | false | 0 | undefined): void {
  if (v !== "" && v !== false && v !== 0 && v !== undefined) o[key] = v as T[K]
}

export function numberJSON(n: Num): NumberJSON {
  const out: NumberJSON = { text: n.text, start: n.start, end: n.end, value: n.value, decimals: n.decimals, kind: n.kind }
  put(out, "role", n.role)
  put(out, "iso", n.iso)
  put(out, "unit", n.unit)
  put(out, "approx", n.approx)
  put(out, "signed", n.signed)
  put(out, "brackets", n.brackets)
  put(out, "words", n.words)
  put(out, "decimal_comma", n.decimal_comma)
  put(out, "scale", n.scale)
  if (n.other) out.other = readingJSON(n.other)
  return out
}

function readingJSON(r: Reading): NonNullable<Mark["other"]> {
  const out: NonNullable<Mark["other"]> = { value: r.value, decimals: r.decimals }
  put(out, "decimal_comma", r.decimal_comma)
  put(out, "iso", r.iso)
  return out
}

export function valueJSON(v: Value): ValueJSON {
  const out: ValueJSON = { source: v.source, path: v.path, value: v.value, kind: v.kind }
  put(out, "role", v.role)
  put(out, "iso", v.iso)
  put(out, "unit", v.unit)
  put(out, "text", v.text)
  return out
}

function matchJSON(m: MatchState): Match {
  const out: Match = { ...valueJSON(m), as: m.as }
  put(out, "how", m.how)
  put(out, "unsigned", m.unsigned)
  put(out, "brackets", m.brackets)
  put(out, "op", m.op)
  if (m.with) out.with = valueJSON(m.with)
  if (m.more?.length) out.more = m.more.map(valueJSON)
  put(out, "working", m.working)
  return out
}

export function markJSON(m: MarkState): Mark {
  const out: Mark = { ...numberJSON(m), status: m.status }
  if (m.match) out.match = matchJSON(m.match)
  put(out, "ambiguous", m.ambiguous)
  put(out, "places", m.places)
  put(out, "weak_because", m.weak_because)
  put(out, "confidence", m.confidence)
  if (m.doubts.length > 0) out.doubts = m.doubts
  if (m.equation) out.equation = m.equation
  return out
}
