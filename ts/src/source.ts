// Step 3: list the numbers in each tool result, and read units from JSON key names. Port of source.go.

import { currencyCodes } from "./currency.ts"
import { settleDates } from "./dates.ts"
import { settle } from "./decimal.ts"
import type { Kind, Num } from "./extract.ts"
import { extractNumbers } from "./extract.ts"
import type { Role } from "./identifiers.ts"
import { digitCount } from "./identifiers.ts"
import { normalize } from "./normalize.ts"
import { formatFloat, trimSpace } from "./text.ts"
import { isBare } from "./weak.ts"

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
  /** "identifier" under an id key or for a code; "either" for a bare number in a JSON string. */
  role: Role
  /** A position's ISO 8601 form: "2015-01-07", "16:00"; "" otherwise. */
  iso: string
  /** "p", "£", "kWh", ...; "" when nothing says. */
  unit: string
  /** As written, for numbers in text and for dates; "" otherwise. */
  text: string
}

/** The numbers in a source, in document order (object keys sorted). Numbers inside JSON strings
 * ("33p/kWh", "2015-01-07") count too. Values under an id key ("order_id", "sku", "phone") are
 * identifiers, and so are codes like "A-1043" anywhere. A bare whole number inside a JSON string
 * ("Room 101") may name or count, so its role is "either". */
export function sourceValues(s: Source): Value[] {
  const out: Value[] = []
  if (s.text) fromText(s, out, "", s.text)
  if (s.data !== undefined && s.data !== null) walk(s, out, "", { kind: "", unit: "" }, "", s.data)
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

/** Words that end a key whose values name things: "order_id", "booking_ref", "postcode", "sku".
 * Only the key's last word counts, so "invoice" makes "invoice" an id key but not "invoice_total". */
const idKeyWords = new Set([
  "id", "ids", "uid", "uuid", "guid", "code", "codes",
  "sku", "skus", "ref", "reference", "serial", "pin",
  "zip", "zipcode", "postcode",
  "phone", "tel", "telephone", "fax", "msisdn",
  "iban", "isbn", "ean", "upc", "gtin",
  "account", "ticket", "invoice", "tracking", "booking",
])

/** Words that end a key whose values name things when another word comes first: "phone_number",
 * "order_no", "room_nr". A key that is only "number" says nothing. */
const numberWords = new Set(["number", "no", "nr", "num"])

/** Whether a key's values name things. */
export function isIDKey(key: string): boolean {
  const words = keyWords(key)
  if (words.length === 0) return false
  const last = words[words.length - 1].toLowerCase()
  return idKeyWords.has(last) || numberWords.has(last) && words.length > 1
}

/** A key's words, split at anything but an ASCII letter or digit, and where a lower-case letter meets
 * a capital: "orderId" is "order", "Id". */
export function keyWords(key: string): string[] {
  return key.split(/[^A-Za-z0-9]+/).flatMap((w) => w.split(/(?<=[a-z])(?=[A-Z])/)).filter((w) => w !== "")
}

/** Key words for an amount of money that don't say the currency: "price", "balance". A value
 * under one is money in an unnamed currency, as schema.org's price is, whose currency is a
 * separate property. "total" is left out: it counts things as often ("total_items"). */
const moneyWords = new Set([
  "price", "prices", "cost", "costs", "amount", "amounts",
  "balance", "refund", "fee", "fees", "fare", "fares", "charge",
])

/** What the values under key are, given what its parent key says. A word naming a unit or
 * currency wins ("price_eur", "cost_kwh"); a money word gives money in an unnamed currency, unless
 * the parent already names one. */
function keyHint(key: string, parent: Hint): Hint {
  const tokens = key.toLowerCase().split(/[^a-z0-9]+/).filter((t) => t !== "")
  for (const token of tokens) {
    if (Object.hasOwn(keyHints, token)) return keyHints[token]
  }
  if (parent.kind !== "money" && tokens.some((t) => moneyWords.has(t))) return { kind: "money", unit: "" }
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

/** Lists the values in v, which sits at path under the hint h. role is "identifier" under an id key;
 * the key covers its own values (and lists of them), not the objects below it. */
function walk(s: Source, out: Value[], path: string, h: Hint, role: Role, v: unknown): void {
  if (Array.isArray(v)) {
    v.forEach((e, i) => walk(s, out, `${path}[${i}]`, h, role, e))
  } else if (typeof v === "object" && v !== null) {
    const o = v as Record<string, unknown>
    for (const k of Object.keys(o).sort(byCodePoint)) {
      walk(s, out, path === "" ? k : `${path}.${k}`, keyHint(k, h), isIDKey(k) ? "identifier" : "", o[k])
    }
  } else if (typeof v === "number") {
    if (role === "identifier") {
      out.push({ source: s.name, path, value: v, kind: "plain", role, iso: "", unit: "", text: formatFloat(v) })
    } else {
      out.push({ source: s.name, path, value: v, kind: h.kind || "plain", role: "", iso: "", unit: h.unit, text: "" })
    }
  } else if (typeof v === "string") {
    if (role === "identifier") code(s, out, path, v)
    else fromText(s, out, path, v)
  }
}

/** A string under an id key: one identifier, the whole string ("A-1043", "+44 20 7946 0958"). A
 * string without digits holds no number, so it gives nothing. */
function code(s: Source, out: Value[], path: string, text: string): void {
  text = trimSpace(text)
  if (digitCount(normalize(text).text) === 0) return
  out.push({ source: s.name, path, value: 0, kind: "plain", role: "identifier", iso: "", unit: "", text })
}

function fromText(s: Source, out: Value[], path: string, text: string): void {
  for (const n of settleDates(settle(extractNumbers(text), "auto"), "auto")) { // still unsettled: read the English way
    let role = n.role
    if (path !== "" && role === "" && isBareWhole(n)) role = "either" // "Room 101": may name or count
    const v: Value = { source: s.name, path, value: n.value, kind: n.kind, role, iso: n.iso, unit: n.unit, text: trimSpace(n.text) }
    out.push(v)
    // 07/01/2015 with nothing to settle it: either day may be meant
    if (n.kind === "date" && n.other) out.push({ ...v, iso: n.other.iso })
  }
}

/** Whether n is a whole number with nothing written around it: no unit, sign, scale word, decimals
 * or words. Only such a number may be an identifier as well as a count. */
export function isBareWhole(n: Num): boolean {
  return isBare(n) && n.decimals === 0 && !n.other && !n.signed && !n.words && n.scale === 0
}

/** Names one value in one source, for telling values apart. A text, or a JSON string, holds many
 * numbers under one path, so the number itself is part of the key. */
export const valueKey = (v: Value): string => JSON.stringify([v.source, v.path, v.text ?? "", v.value])

/** Whether the source says what the value is: a share, pence, kWh, a date... */
export const hasKnownUnit = (v: Value): boolean => !(v.kind === "plain" && v.unit === "")
