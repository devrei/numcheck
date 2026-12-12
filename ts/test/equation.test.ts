// Port of equation_test.go: the sums an answer writes out.
import assert from "node:assert/strict"
import { test } from "node:test"
import { check } from "../src/check.ts"
import { explain } from "../src/explain.ts"

const src = [{ name: "t", data: { certificates: [500, 250, 250], gift_cards: [198, 129], fare: 1625, business: 304, legs: [464, 202], rate: 0.2 } }]

// A number's text: what explain gives, then its confidence; "-" for a sum left alone (no equation).
const cases: [string, Record<string, string>][] = [
  ["Gift cards: $198 + $129 = $327.", { "$327": "$327 derived: $198 + $129 = $327 (worked out in the answer) high" }],
  ["Gift cards total $327 ($198 + $129).", { "$327": "$327 derived: $198 + $129 = $327 (worked out in the answer) high" }],
  ["Total ($198 + $129 = $327).", { "$327": "$327 derived: $198 + $129 = $327 (worked out in the answer) high" }],
  ["**Outbound**: ($464 + $202) × 3 = $1,998", { "$1,998": "$1,998 derived: ($464 + $202) × 3 = $1,998 (worked out in the answer) medium" }],
  ["Fare: $1,625 x 2 passengers = $3,250", { "$3,250": "$3,250 derived: $1,625 x 2 passengers = $3,250 (worked out in the answer) medium" }],
  ["**$1,625** − **$198** = **$1,427**", { "$1,427": "$1,427 derived: $1,625 − $198 = $1,427 (worked out in the answer) high" }],
  ["Remaining: $1,625 - $198 = $1,472.", { "$1,472": "$1,472 miscalculated: $1,625 - $198 is $1,427 " }],
  ["Found anyway: $500 + $129 = $1,625.", { "$1,625": "$1,625 miscalculated: $500 + $129 is $629 " }],
  ["Total available: $1,327. Remaining: $1,625 - $1,327 = $298.", { "$298": "$298 near $304 (t: business) " }],
  ["Gift cards: $198 + $129 = $327. You pay $1,625 - $327 = $1,298.", { "$1,298": "$1,298 derived: $1,625 - $327 = $1,298 (worked out in the answer) high" }],
  ["2 bags ($50 + $50)", { "2": "-" }],
  ["About $198 + $129 = $330.", { "$330": "-" }],
  ["20% of $1,625 = $325", { "$325": "-" }],
  ["Totals: $198 + $129) = $327", { "$327": "-" }],
  ["Refund to the card ending in 6918 (5-7 business days).", { "6918": "-" }],
  ["= ($282 + $443) - ($323 + $180) = $725 - $503 = $222", { "$725": "-" }],
  ["Option 2: $1,625 = the fare", { "$1,625": "$1,625 found (t: fare) high" }],
]

test("the sums an answer writes out are checked", () => {
  for (const [answer, want] of cases) {
    for (const m of check(answer, src)) {
      const w = want[m.text]
      if (w === undefined) continue
      if (w === "-") assert.equal(m.equation, undefined, `${answer}: ${m.text}`)
      else assert.equal(explain(m) + " " + (m.confidence ?? ""), w, answer)
    }
  }
})
