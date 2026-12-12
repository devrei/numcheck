// The identifier tests from identifiers_test.go and source_test.go.
import assert from "node:assert/strict"
import { test } from "node:test"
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
