// Step 3: list the numbers in each tool result, and read units from JSON key names. Port of source.go.

import { currencyCodes } from "./currency.ts"
import { settle } from "./decimal.ts"
import type { Kind } from "./extract.ts"
import { extractNumbers } from "./extract.ts"
import { trimSpace } from "./text.ts"

/** One tool result the model was given: parsed JSON in data, or plain text in text. */
export interface Source {
  name: string
  data?: unknown
  text?: string
}

/** One number in a source. */
export interface Value {
  source: string
  /** Where it sits in the JSON: "shares.before", "days[3]"; "" for text. */
  path: string
  value: number
  /** From the key name for JSON numbers (see Hint); as written for numbers in text. */
  kind: Kind
  /** "p", "£", "kWh", ...; "" when nothing says. */
  unit: string
  /** As written, for numbers in text and for dates; "" otherwise. */
  text: string
}

/** The numbers in a source, in document order (object keys sorted). Numbers inside JSON strings
 * ("33p/kWh", "2015-01-07") count too. */
export function sourceValues(s: Source): Value[] {
  const out: Value[] = []
  if (s.text) fromText(s, out, "", s.text)
  if (s.data !== undefined && s.data !== null) walk(s, out, "", { kind: "", unit: "" }, s.data)
  return out
}

/** What a JSON key says about the numbers under it: "price_p" holds pence, "cost_gbp" pounds,
 * "wh_by_hour" watt-hours, "share_of_uses" fractions. A key without a hint passes its parent's on. */
interface Hint {
  kind: Kind | ""
  unit: string
}

const keyHints: Record<string, Hint> = {
  p: { kind: "money", unit: "p" }, pence: { kind: "money", unit: "p" },
  pounds: { kind: "money", unit: "£" }, euros: { kind: "money", unit: "€" }, dollars: { kind: "money", unit: "$" },
  pesos: { kind: "money", unit: "₱" }, won: { kind: "money", unit: "₩" }, yen: { kind: "money", unit: "¥" },
  yuan: { kind: "money", unit: "CN¥" }, rmb: { kind: "money", unit: "CN¥" }, rupees: { kind: "money", unit: "₹" },
  reais: { kind: "money", unit: "R$" }, lira: { kind: "money", unit: "₺" },
  pct: { kind: "percent", unit: "" }, percent: { kind: "percent", unit: "" }, percentage: { kind: "percent", unit: "" },
  share: { kind: "share", unit: "" }, shares: { kind: "share", unit: "" }, ratio: { kind: "share", unit: "" },
  fraction: { kind: "share", unit: "" }, proportion: { kind: "share", unit: "" },
  kwh: { kind: "plain", unit: "kWh" }, wh: { kind: "plain", unit: "Wh" }, kw: { kind: "plain", unit: "kW" },
  w: { kind: "plain", unit: "W" }, watts: { kind: "plain", unit: "W" },
}
// Currency codes as key words: "price_eur", "cost_krw" (currency.ts). "try" (Turkish lira) is left
// out: in a key it is far more often the English word.
for (const [code, unit] of Object.entries(currencyCodes)) {
  if (code !== "TRY") keyHints[code.toLowerCase()] = { kind: "money", unit }
}

function keyHint(key: string, parent: Hint): Hint {
  for (const token of key.toLowerCase().split(/[^a-z0-9]+/)) {
    if (token !== "" && Object.hasOwn(keyHints, token)) return keyHints[token]
  }
  return parent
}

/** Orders strings by code point, as Go sorts them (JavaScript's default sort orders UTF-16 units). */
function byCodePoint(a: string, b: string): number {
  const x = [...a], y = [...b]
  for (let i = 0; i < Math.min(x.length, y.length); i++) {
    const d = x[i].codePointAt(0)! - y[i].codePointAt(0)!
    if (d !== 0) return d
  }
  return x.length - y.length
}

function walk(s: Source, out: Value[], path: string, h: Hint, v: unknown): void {
  if (Array.isArray(v)) {
    v.forEach((e, i) => walk(s, out, `${path}[${i}]`, h, e))
  } else if (typeof v === "object" && v !== null) {
    const o = v as Record<string, unknown>
    for (const k of Object.keys(o).sort(byCodePoint)) {
      walk(s, out, path === "" ? k : `${path}.${k}`, keyHint(k, h), o[k])
    }
  } else if (typeof v === "number") {
    out.push({ source: s.name, path, value: v, kind: h.kind || "plain", unit: h.unit, text: "" })
  } else if (typeof v === "string") {
    fromText(s, out, path, v)
  }
}

function fromText(s: Source, out: Value[], path: string, text: string): void {
  for (const n of settle(extractNumbers(text), "auto")) { // still unsettled: read the English way
    out.push({ source: s.name, path, value: n.value, kind: n.kind, unit: n.unit, text: trimSpace(n.text) })
  }
}

/** Names one value in one source, for telling values apart. */
export const valueKey = (v: Value): string => JSON.stringify([v.source, v.path])

/** Whether the source says what the value is: a share, pence, kWh, a date... */
export const hasKnownUnit = (v: Value): boolean => !(v.kind === "plain" && v.unit === "")
