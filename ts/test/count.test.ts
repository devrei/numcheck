// Port of count_test.go: a number that names a list's size.
import assert from "node:assert/strict"
import { test } from "node:test"
import { check } from "../src/check.ts"
import { explain } from "../src/explain.ts"

test("a number followed by a list's name is found as its size", () => {
  const src = [{ name: "t", data: {
    reservation: { passengers: [{ first_name: "A" }, { first_name: "B" }], flights: [{ price: 77 }, { price: 94 }, { price: 89 }] },
    variants: { a: { price: 1 }, b: { price: 2 }, c: { price: 3 }, d: { price: 4 } }, entries: [1, 2, 3, 4, 5], user: { saved_passengers: [{ first_name: "C" }] },
  } }]
  for (const [answer, want] of Object.entries({
    "Total for 2 passengers.": "2 found (t: reservation.passengers, 2 as the number of entries) high",
    "3 flights in all.": "3 found (t: reservation.flights, 3 as the number of entries) high",
    "2 checked passengers.": "2 found (t: reservation.passengers, 2 as the number of entries) high",
    "4 variants.": "4 found (t: variants, 4 as the number of entries) high",
    "1 saved passenger.": "1 found (t: user.saved_passengers, 1 as the number of entries) high",
    "Only 1 passenger here.": "1 weak: a single digit (t: variants.a.price) low",
    "5 entry, then": "5 found (t: entries, 5 as the number of entries) high",
    "1 passenger.": "1 weak: a single digit (t: variants.a.price) low",
    "It ran 2 times.": "2 weak: a single digit (t: variants.b.price) low",
    "3 passengers.": "3 weak: a single digit (t: variants.c.price) low",
  })) {
    const [m] = check(answer, src)
    assert.equal(explain(m) + " " + m.confidence, want, answer)
  }
})
