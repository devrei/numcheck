// The role tests from identifiers_test.go, positions_test.go and source_test.go.
import assert from "node:assert/strict"
import { test } from "node:test"
import { check } from "../src/check.ts"
import { settleDates } from "../src/dates.ts"
import { explain } from "../src/explain.ts"
import { extractNumbers } from "../src/extract.ts"
import { idKey } from "../src/identifiers.ts"
import { isIDKey, sourceValues } from "../src/source.ts"

test("extractNumbers reads codes as identifiers", () => {
  const cases: [string, string[]][] = [
    ["Order A-1043 has 3 items.", ["id:A-1043", "3"]],
    ["Ticket #1043, row 12", ["id:#1043", "12"]],
    ["See No. 1043 and Nr.2044 and № 3051.", ["id:No. 1043", "id:Nr.2044", "id:№ 3051"]],
    ["A4 paper, MP3, COVID-19, #12", ["19", "12"]],
    ["v1.2.3 and v10.2.3", []],
    ["EUR1200 in total", ["EUR1200"]],
  ]
  for (const [text, want] of cases) {
    const got = extractNumbers(text).map((n) => (n.role === "identifier" ? "id:" : "") + n.text)
    assert.deepEqual(got, want, text)
  }
})

test("idKey ignores case, separators and number signs", () => {
  for (const [code, want] of [["A-1043", "A1043"], ["#a_1043", "A1043"], ["No. 1043", "1043"], ["١٠٤٣", "1043"], ["ß-123", "123"]]) {
    assert.equal(idKey(code), want, code)
  }
})

test("sourceValues gives values their roles", () => {
  const data = {
    order_id: 1043, sku: "SKU-20417", phone_number: "+44 20 7946 0958", invoice_total: 42,
    ids: [7, 8], booking: { nights: 3 }, room: "Room 101", note: "A-1044 shipped, 2.5 kg", code: "none", number: 5,
  }
  const got = Object.fromEntries(sourceValues({ name: "s", data }).map((v) => [`${v.path} ${v.text}`, v.role]))
  assert.deepEqual(got, {
    "booking.nights ": "", "ids[0] 7": "identifier", "ids[1] 8": "identifier", "invoice_total ": "",
    "note A-1044": "identifier", "note 2.5": "", "number ": "", "order_id 1043": "identifier",
    "phone_number +44 20 7946 0958": "identifier", "room 101": "either", "sku SKU-20417": "identifier",
  })
  assert.equal(sourceValues({ name: "t", text: "Room 101" })[0].role, "")
})

test("isIDKey reads a key's last word", () => {
  for (const [key, want] of Object.entries({
    id: true, order_id: true, orderId: true, OrderID: true, "booking-ref": true, postcode: true,
    phone_number: true, room_no: true, number: false, invoice_total: false, idle_watts: false, price_p: false,
  })) assert.equal(isIDKey(key), want, key)
})

test("extractNumbers reads ISO 8601 positions", () => {
  const cases: [string, string][] = [
    ["at 2025-03-04T14:30:00Z", "2025-03-04=2025-03-04 14:30:00Z=14:30:00"],
    ["2025-03-04T14:30:00.250+09:00.", "2025-03-04=2025-03-04 14:30:00.250+09:00=14:30:00"],
    ["at 14:30:15 sharp", "14:30:15=14:30:15"],
    ["at 9:05:30", "9:05:30=09:05:30"],
    ["from 4 p.m. to 16時", "4 p.m.=16:00 16時=16:00"],
    ["٢٠١٥-٠١-٠٧", "٢٠١٥-٠١-٠٧=2015-01-07"],
    ["2015-13-45", ""], ["25:61:00", ""], ["x2015-01-07", ""],
  ]
  for (const [text, want] of cases) {
    const got = extractNumbers(text).filter((n) => n.role === "position").map((n) => `${n.text}=${n.iso}`)
    assert.equal(got.join(" "), want, text)
  }
})

test("times compare by distance on the clock", () => {
  const src = [{ name: "s", data: { start: "2025-03-04T23:55:20Z" } }]
  for (const [answer, want] of Object.entries({
    "at 23:55": "found", "at 23:55:20": "found", "at 23:55:40": "near", "at 00:05": "near",
    "at 00:20": "not_found", "at around 00:20": "near", "at 11:55 p.m.": "found", "at 23:00": "not_found",
  })) {
    const got = check(answer, src).filter((m) => m.kind === "time").map((m) => m.status)
    assert.deepEqual(got, [want], answer)
  }
})

test("extractNumbers reads dates written with month names or 年月日", () => {
  const cases: [string, string][] = [
    ["2015年1月7日に", "2015年1月7日=2015-01-07"], ["2015년 1월 7일에", "2015년 1월 7일=2015-01-07"],
    ["7 января 2015 г.", "7 января 2015=2015-01-07"], ["٧ يناير ٢٠١٥", "٧ يناير ٢٠١٥=2015-01-07"],
    ["7 בינואר 2015", "7 בינואר 2015=2015-01-07"], ["7 जनवरी 2015", "7 जनवरी 2015=2015-01-07"],
    ["৭ জানুয়ারি ২০১৫", "৭ জানুয়ারি ২০১৫=2015-01-07"], ["7 มกราคม 2558", "7 มกราคม 2558=2015-01-07"],
    ["2015 ж. 7 қаңтар", "2015 ж. 7 қаңтар=2015-01-07"], ["ngày 7 tháng 1 năm 2015", "7 tháng 1 năm 2015=2015-01-07"],
    ["noong Enero 7, 2015", "Enero 7, 2015=2015-01-07"], ["ika-7 ng Enero 2015", "ika-7 ng Enero 2015=2015-01-07"],
    ["the 7th of January", "7th of January=--01-07"], ["Dec 5, 2025", "Dec 5, 2025=2025-12-05"],
    ["set 5 timers", ""], ["31 April 2015", ""], ["listopad 5", ""],
    ["May 28-29, 2024", "May 28=2024-05-28 29, 2024=2024-05-29"], ["28–29 May 2024", "28=2024-05-28 29 May 2024=2024-05-29"],
    ["Enero 7-8, 2015", "Enero 7=2015-01-07 8, 2015=2015-01-08"], ["7–8 января 2015 г.", "7=2015-01-07 8 января 2015=2015-01-08"],
    ["May 10-11", "May 10=--05-10 11=--05-11"], ["28–31 February 2024", ""],
  ]
  for (const [text, want] of cases) {
    const got = extractNumbers(text).filter((n) => n.kind === "date").map((n) => `${n.text}=${n.iso}`)
    assert.equal(got.join(" "), want, text)
  }
})

test("all-number dates and era years, settled day or month first", () => {
  const cases: [string, string][] = [
    ["令和7年1月7日", "令和7年1月7日=2025-01-07"], ["令和元年5月1日", "令和元年5月1日=2019-05-01"],
    ["民國104年1月7日", "民國104年1月7日=2015-01-07"], ["2015. 1. 7.", "2015. 1. 7.=2015-01-07"],
    ["07.01.2015", "07.01.2015=2015-01-07"], ["03/25/2015", "03/25/2015=2015-03-25"],
    ["07/01/2015", "07/01/2015=2015-01-07/2015-07-01"],
    ["from 03/25/2015 to 07/04/2015", "03/25/2015=2015-03-25 07/04/2015=2015-07-04"],
    ["07/01-2015", ""], ["1.234.567", ""],
  ]
  for (const [text, want] of cases) {
    const got = settleDates(extractNumbers(text), "auto").filter((n) => n.kind === "date")
      .map((n) => `${n.text}=${n.iso}` + (n.other ? `/${n.other.iso}` : ""))
    assert.equal(got.join(" "), want, text)
  }
  const us = [{ name: "s", data: { due: "2015-07-01" } }]
  assert.equal(check("Due 07/01/2015.", us)[0].status, "found")
  assert.equal(check("Due 07/01/2015.", us, { dateOrder: "day" })[0].status, "not_found")
  assert.equal(explain(check("Due 07/01/2015.", us)[0]), "07/01/2015 found (read as 2015-07-01; s: due)")
})

test("confidence and doubts", () => {
  const src = [{ name: "s", data: {
    total_gbp: 42.5, share_of_uses: 0.41, items: 12, rate: 0.32, kwh: 3, runs: 3,
    change_pct: -5, order_id: 1043, due: "2015-01-07", count_a: 250, count_b: 250, x: 0.5,
  } }]
  for (const [answer, want] of Object.entries({
    "It cost £42.50.": "high", "41% of uses.": "high",
    "32% of the time.": "medium: converted though the source gives no unit, few digits shown",
    "12 items.": "medium: few digits shown", "Half: 0.5.": "low: very few digits shown",
    "Use fell 5%.": "medium: sign left off", "Order 1043.": "medium: a bare number matched an identifier",
    "Order #1043.": "high", "Due 7 January.": "medium: no year given", "It ran 3 times.": "low: a single digit",
    "250 of them.": "medium: given by more than one value", "About £60.": "",
  })) {
    const [m] = check(answer, src)
    const got = m.confidence ? m.confidence + (m.doubts ? ": " + m.doubts.join(", ") : "") : ""
    assert.equal(got, want, answer)
  }
})

test("money in brackets matches a negative value without doubting its sign", () => {
  const src = [{ name: "t", data: { balance_gbp: -12.5, fee_gbp: 12 } }]
  for (const [answer, want] of Object.entries({
    "Balance (£12.50).": "£12.50 found (t: balance_gbp, -12.5 written in brackets) high",
    "The fee (£12) is due.": "£12 found (t: fee_gbp) high",
    "Balance £12.50.": "£12.50 found (t: balance_gbp, -12.5 without its sign) medium",
    "Balance (12.50).": "12.50 found (t: balance_gbp, -12.5 without its sign) medium",
  })) {
    const [m] = check(answer, src)
    assert.equal(explain(m) + " " + m.confidence, want, answer)
  }
})
