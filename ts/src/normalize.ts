// Part of step 1: before numbers are found, every script's digits are written 0-9, and Chinese and
// Japanese numerals become digits too (numerals.ts). Port of normalize.go.
//
// Arabic writes 41 as ٤١, Persian as ۴۱, Hindi as ४१, Bengali as ৪১, Thai as ๔๑, and Chinese and
// Japanese text often uses full-width ４１. Unicode gives every such digit the "decimal digit"
// category, in runs of ten from zero, so one rule reads them all (digitValue); there is no list
// of scripts to keep up to date.
//
// A few marks are rewritten too: the Arabic decimal and thousands separators (٫ ٬) and the Arabic
// and full-width percent signs (٪ ％). Energy units written in other scripts become their ASCII
// symbols, so 3.5千瓦时 is 3.5 kWh (and the 千 in it is not read as "thousand").
//
// Rewriting changes positions, so Normalized remembers where each unit came from, and the numbers
// found are given positions and text from the original.

import { numeralAt } from "./numerals.ts"
import { charAt, isDigit } from "./text.ts"

/** A text rewritten for finding numbers, with a map back to the original. */
export interface Normalized {
  text: string
  /** from[i] is the original position of unit i of text; from[text.length] is the original's length. */
  from: number[]
}

/** Marks rewritten to their ASCII form. */
const asciiMarks: Record<string, string> = {
  "٫": ".", // U+066B ARABIC DECIMAL SEPARATOR
  "٬": ",", // U+066C ARABIC THOUSANDS SEPARATOR
  "٪": "%", // U+066A ARABIC PERCENT SIGN
  "％": "%", // U+FF05 FULLWIDTH PERCENT SIGN
}

/** Energy and power units in other scripts, longest first, and their symbols. */
const unitNames: [string, string][] = [
  ["キロワット時", "kWh"], ["킬로와트시", "kWh"], ["千瓦时", "kWh"], ["千瓦時", "kWh"], ["кВт·ч", "kWh"],
  ["кВт⋅ч", "kWh"], ["кВтч", "kWh"], ["キロワット", "kW"], ["킬로와트", "kW"], ["千瓦", "kW"],
  ["кВт", "kW"], ["瓦时", "Wh"], ["瓦時", "Wh"], ["Вт·ч", "Wh"], ["Вт", "W"],
]

export function normalize(text: string): Normalized {
  let out = ""
  const from: number[] = []
  const write = (s: string, at: number) => {
    out += s
    for (let j = 0; j < s.length; j++) from.push(at)
  }
  for (let i = 0; i < text.length;) {
    const unit = unitNameAt(text, i) // 千瓦时 → kWh
    if (unit) {
      write(unit[1], i)
      i += unit[0].length
      continue
    }
    const numeral = numeralAt(text, i) // 四十一 → 41 (numerals.ts)
    if (numeral.n > 0) {
      write(numeral.digits, i)
      i += numeral.n
      continue
    }
    const c = charAt(text, i)
    if (c.codePointAt(0)! > 0x7f && isDigit(c)) {
      write(String(digitValue(c)), i)
    } else if (c in asciiMarks) {
      write(asciiMarks[c], i)
    } else {
      out += c
      for (let j = 0; j < c.length; j++) from.push(i + j)
    }
    i += c.length
  }
  from.push(text.length)
  return { text: out, from }
}

/** The unit name starting at text[i], and its symbol. */
function unitNameAt(text: string, i: number): [string, string] | undefined {
  return unitNames.find(([name]) => text.startsWith(name, i))
}

/** The value, 0-9, of a decimal digit in any script. Unicode places each script's digits in a run
 * of ten from zero, and runs that touch (as the mathematical digits do) are whole runs of ten, so
 * the digit's place counted from the start of its run, modulo ten, is its value. */
export function digitValue(c: string): number {
  const cp = c.codePointAt(0)!
  let start = cp
  while (isDigit(String.fromCodePoint(start - 1))) start--
  return (cp - start) % 10
}
