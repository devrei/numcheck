// Text helpers that do what Go's unicode, strings and strconv packages do for the Go library, so
// this port reads text the same way.
//
// Go works on UTF-8 bytes; JavaScript strings are UTF-16. Positions here (Num.start, Num.end) are
// UTF-16 indices, which is what String.prototype.slice takes. A "character" below is one code
// point, which may be two UTF-16 units.

const letter = /\p{L}/u
const digit = /\p{Nd}/u

/** Korean, Chinese, Japanese, Thai, Lao, Khmer and Myanmar write words without spaces, so a
 * number may touch letters on either side: "約41%", "12,000원입니다", "ประมาณ41%". */
const unspaced =
  /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}\p{Script=Thai}\p{Script=Lao}\p{Script=Khmer}\p{Script=Myanmar}]/u

export const isLetter = (c: string): boolean => letter.test(c)
/** A decimal digit in any script: 4, ٤, ४, ４. */
export const isDigit = (c: string): boolean => digit.test(c)
export const isUnspaced = (c: string): boolean => unspaced.test(c)

/** Whether c would make a number touching it part of a word ("A4", "x2"). */
export const wordLetter = (c: string): boolean => isLetter(c) && !isUnspaced(c)

/** The character starting at i, or "" at the end. */
export function charAt(s: string, i: number): string {
  const cp = s.codePointAt(i)
  return cp === undefined ? "" : String.fromCodePoint(cp)
}

/** The character ending at i, or "" at the start. */
export function charBefore(s: string, i: number): string {
  if (i <= 0) return ""
  const low = s.charCodeAt(i - 1)
  if (low >= 0xdc00 && low <= 0xdfff && i >= 2) {
    const high = s.charCodeAt(i - 2)
    if (high >= 0xd800 && high <= 0xdbff) return s.slice(i - 2, i)
  }
  return s[i - 1]
}

/** The last character of s, or "". */
export const lastChar = (s: string): string => charBefore(s, s.length)

/** s with the characters that mean something in a regular expression escaped (Go's QuoteMeta). */
export const quoteMeta = (s: string): string => s.replace(/[\\^$.*+?()[\]{}|/]/g, "\\$&")

/** A pattern matching the word w exactly. With caseless, case is ignored, as inside Go's (?i:...):
 * each letter becomes [xX]. A space also matches a no-break space ("per cent", "mil millones"). */
export function quoteWord(w: string, caseless: boolean): string {
  let out = ""
  for (const c of w) {
    if (c === " ") {
      out += "[ \\u{00A0}]"
      continue
    }
    const lower = c.toLowerCase()
    const upper = c.toUpperCase()
    const single = [...lower].length === 1 && [...upper].length === 1
    out += caseless && lower !== upper && single ? `[${lower}${upper}]` : quoteMeta(c)
  }
  return out
}

/** Whether w ends in a Latin letter, so a pattern for it needs \b: "uhr" is not the start of "uhrzeit". */
export function endsLatin(w: string): boolean {
  const last = w.charCodeAt(w.length - 1)
  return last < 128 && /[a-z]/i.test(w[w.length - 1])
}

/** Go's strings.TrimSpace, close enough: JavaScript's trim also drops a byte-order mark. */
export const trimSpace = (s: string): string => s.trim()

/** Go's math.Round: halves round away from zero, so -2.5 is -3 (JavaScript's Math.round gives -2). */
export function round(x: number): number {
  return x < 0 ? -Math.round(-x) : Math.round(x)
}

/** Go's strconv.FormatFloat(v, 'f', -1, 64): the shortest digits that read back as v, never in
 * exponent form (1e21 is written out in full). */
export function formatFloat(v: number): string {
  const s = String(v)
  const e = s.indexOf("e")
  if (e < 0) return s
  const negative = s.startsWith("-")
  const mantissa = s.slice(negative ? 1 : 0, e)
  const exponent = Number(s.slice(e + 1))
  const point = mantissa.indexOf(".")
  const digits = mantissa.replace(".", "")
  const at = (point < 0 ? mantissa.length : point) + exponent // where the decimal point goes
  let out: string
  if (at <= 0) out = "0." + "0".repeat(-at) + digits
  else if (at >= digits.length) out = digits + "0".repeat(at - digits.length)
  else out = digits.slice(0, at) + "." + digits.slice(at)
  return (negative ? "-" : "") + out
}

/** Go's strconv.FormatFloat(v, 'f', d, 64). An exact tie (0.125 to 2 places) rounds up here and
 * to even in Go; such ties only change how a closest value is shown, never a mark. */
export const formatFixed = (v: number, d: number): string => v.toFixed(d)
