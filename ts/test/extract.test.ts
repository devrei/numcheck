// Port of extract_test.go, with a few cases from the other Go tests for scripts, numerals,
// fractions and signs. testdata/cases.json (cases.test.ts) covers the rest.

import assert from "node:assert/strict"
import { test } from "node:test"
import { settle } from "../src/decimal.ts"
import { extractNumbers } from "../src/extract.ts"
import type { Kind } from "../src/extract.ts"

type Want = [text: string, value: number, decimals: number, kind: Kind, unit: string, approx: boolean]

const cases: [string, Want[]][] = [
  ["It used 1.43 kWh a day.", [["1.43 kWh", 1.43, 2, "plain", "kWh", false]]],
  ["roughly 41 % of uses", [["41 %", 41, 0, "percent", "", true]]],
  ["£0.47 per cycle at 33p", [["£0.47", 0.47, 2, "money", "£", false], ["33p", 33, 0, "money", "p", false]]],
  ["£1,250 a year", [["£1,250", 1250, 0, "money", "£", false]]],
  ["during the 4‑7 p.m. peak", [["4", 16, 0, "time", "", false], ["7 p.m.", 19, 0, "time", "", false]]],
  ["the 16:00-19:00 peak", [["16:00", 16, 0, "time", "", false], ["19:00", 19, 0, "time", "", false]]],
  ["between 30-40%", [["30", 30, 0, "percent", "", false], ["40%", 40, 0, "percent", "", false]]],
  ["2–5 € each", [["2", 2, 0, "money", "€", false], ["5 €", 5, 0, "money", "€", false]]], // a currency after is shared
  ["Option 2 - $500", [["2", 2, 0, "plain", "", false], ["$500", 500, 0, "money", "$", false]]], // before, it is not
  ["about 2-3 kWh", [["2", 2, 0, "plain", "kWh", true], ["3 kWh", 3, 0, "plain", "kWh", true]]],
  ["on 2015-01-07, home 2", [["2015-01-07", 0, 0, "date", "", false], ["2", 2, 0, "plain", "", false]]],
  ["A4 paper, v1.2.3, COVID19", []],
  ["It ran 3 times.", [["3", 3, 0, "plain", "", false]]],
  ["12 a.m. and 12 p.m.", [["12 a.m.", 0, 0, "time", "", false], ["12 p.m.", 12, 0, "time", "", false]]],
  ["Departure 06:00 PM, back by 9 A.M.", [["06:00 PM", 18, 0, "time", "", false], ["9 A.M.", 9, 0, "time", "", false]]],
  ["from 4-7 PM", [["4", 16, 0, "time", "", false], ["7 PM", 19, 0, "time", "", false]]],
  ["4 people", [["4", 4, 0, "plain", "", false]]],
  ["Итого 1 234,5 кВт·ч", [["1 234,5 кВт·ч", 1234.5, 1, "plain", "kWh", false]]],
  ["population 1 234 567", [["1 234 567", 1234567, 0, "plain", "", false]]],
  ["3 120 kWh", [["3 120 kWh", 3120, 0, "plain", "kWh", false]]], // a unit follows: one number
  ["days 3 120", [["3", 3, 0, "plain", "", false], ["120", 120, 0, "plain", "", false]]],
  // Other scripts, numerals, fractions and signs.
  ["使用の約４１％が夕方", [["４１％", 41, 0, "percent", "", true]]],
  ["حوالي ٤١٪", [["٤١٪", 41, 0, "percent", "", true]]],
  ["年間一万二千円", [["一万二千円", 12000, 0, "money", "¥", false]]],
  ["1만 2천원", [["1만 2천원", 12000, 0, "money", "₩", false]]],
  ["a third of runs", [["a third", 33, 0, "percent", "", true]]],
  ["3分の1が夜", [["3分の1", 33, 0, "percent", "", true]]],
  ["twice as much", [["twice", 2, 0, "multiple", "", true]]],
  ["$100 times the number of passengers", [["$100", 100, 0, "money", "$", false]]], // an amount times something
  ["a change of −5%", [["−5%", -5, 0, "percent", "", false]]],
  ["minus 3 kWh", [["minus 3 kWh", -3, 0, "plain", "kWh", false]]],
  ["balance £-12.50", [["£-12.50", -12.5, 2, "money", "£", false]]], // the currency before the sign
  ["net USD -40", [["USD -40", -40, 0, "money", "$", false]]],
  ["fell to \u201140 °C", [["\u201140", -40, 0, "plain", "", false]]], // a no-break hyphen as a minus
]

test("extractNumbers reads numbers as the Go library does", () => {
  for (const [input, want] of cases) {
    const got = extractNumbers(input)
    assert.equal(got.length, want.length, `${input}: got ${JSON.stringify(got)}`)
    want.forEach(([text, value, decimals, kind, unit, approx], i) => {
      const g = got[i]
      assert.deepEqual([g.text, g.value, g.decimals, g.kind, g.unit, g.approx], [text, value, decimals, kind, unit, approx], input)
      assert.equal(input.slice(g.start, g.end), g.text, `${input}: positions`)
    })
  }
})

test("words just before a number are read at the end of a long text", () => {
  const long = "Policy text, 12 rules. ".repeat(2000)
  const ns = extractNumbers(long + "about 41%, minus 3 kWh, 오후 4시").slice(-3)
  assert.equal(ns[0]!.approx, true)
  assert.equal(ns[1]!.value, -3)
  assert.equal(ns[1]!.text, "minus 3 kWh")
  assert.equal(ns[2]!.value, 16)
})

test("an amount of money has no three-decimal reading, and settles the answer's other numbers", () => {
  const cases: [string, [string, number][]][] = [
    ["It costs $1,000.", [["$1,000", 1000]]],
    ["Es kostet 1.234 €.", [["1.234 €", 1234]]],
    ["$1,327 for 1,250 kWh", [["$1,327", 1327], ["1,250 kWh", 1250]]],
    ["1.234 € für 1.250 kWh", [["1.234 €", 1234], ["1.250 kWh", 1250]]],
  ]
  for (const [text, want] of cases) {
    const got = settle(extractNumbers(text), "auto")
    assert.deepEqual(got.map((n) => [n.text, n.value]), want, text)
    assert.ok(got.every((n) => !n.other), text)
  }
  assert.ok(settle(extractNumbers("1,250 kWh"), "auto")[0]!.other, "not money: still read two ways")
})
