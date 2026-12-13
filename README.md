# numcheck

[![Tests](https://github.com/devrei/numcheck/actions/workflows/tests.yml/badge.svg)](https://github.com/devrei/numcheck/actions/workflows/tests.yml)

Checks every number in an AI answer against the tool results the model was given.

**Try it:** [open the browser playground](https://devrei.github.io/numcheck/).

Each number in the answer is marked:

- **found**: it matches a value in the tool results, allowing for the rounding the answer shows
- **weak**: found, but proves little: a bare single digit, or a bare number several values give ("It ran 3 times": most tool results hold a 3 somewhere)
- **derived**: no value gives it, but two do (1.43 kWh × 33p = £0.47), or it totals several the answer lists ($186.06 + $202.13 + $339.85 = $728.04)
- **near**: it is close to a value but doesn't match it. A near number that two other values the answer quotes work out is derived instead: "$314 ($137 + $177)" beside a $315 fare
- **not found**: nothing in the tool results is close; the nearest value is reported
- **miscalculated**: the answer writes out a sum and gets it wrong: "$171 × 2 = $402" (it is $342)

When an answer shows its working, "$1,625 - $1,327 = $298" or "$314 ($137 + $177)", numcheck checks the sum itself rather than searching the tool results: it does the arithmetic with the numbers the answer writes. If the result agrees and every number in the working traces back (found, derived, or the result of an earlier sum), the result is derived, worked out in the answer; a sum can build on an earlier one. If it disagrees, the result is miscalculated. Only + − × ÷ and brackets on plain numbers and money count, so a range like "5-7 days" or a hedged "about $300" is left alone. A whole number that multiplies, "$146 × 3 passengers", is taken as a count the answer gives.

A number followed by the name of a list in the tool results is found as the list's size: "2 passengers" for `"passengers": [{…}, {…}]`, "1 saved passenger" for a `saved_passengers` list of one. A bare "2" never matches a size, so counts add no chance matches.

A found, weak or derived number also gets a **confidence**: high, medium or low, with the doubts behind it. A sum the answer writes out is as sure as its least sure number. `£42.50` found in a `total_gbp` field is high; `12` found among untyped numbers is medium ("few digits shown"); a weak number is low. Doubts include a unit left off, a conversion from a value with no unit, more than one value giving the number, a dropped sign, a date with no year, an identifier given only by its number and a number read two ways. The worst doubt decides.

![numcheck run on two real answers: in the first, 42% is marked near because the tool said 0.41; in the second, £0.47 is marked derived: the model worked it out as 1.43 kWh × 33p](docs/numcheck.gif)

### Not every number is a quantity

"Order A-1043 has 3 items, due at 16:00" holds three numbers that do different jobs: 3 counts, A-1043 names, and 16:00 marks a point on the clock. numcheck reads each number's role and compares it only in ways that make sense for that role, so the digits of a SKU can't confirm a stock count.

| Role | Examples | Compared |
|---|---|---|
| quantity | £42.50, 3 hours, 41%, a JSON number | as a number: rounding, conversions, near, derived |
| identifier | `A-1043`, `SKU20417`, `#1043`; any value under a key like `order_id`, `sku`, `booking_ref`, `postcode`, `phone_number` | only as the same code, ignoring case and separators; one typo is near. A record name like `gift_card_7359776` also matches its number alone (`#7359776`), at medium confidence |
| position | dates and times of day: 2015-01-07, 07/01/2015, 7 January 2015, ika-7 ng Enero, 7 มกราคม 2558, 令和7年1月7日, 16:00, 4 p.m., 16時, `2025-03-04T14:30:00Z` | by their [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) form: the same date, the same minute; a time within 15 minutes is near (30 when hedged), round midnight too; never added or multiplied |
| either | a bare whole number inside a JSON string: `"Room 101"` | both ways |

A code is read as an identifier when it has at least three digits and starts with a letter or follows `#`, `№`, `No.` or `Nr.`; `A4`, `MP3` and `COVID-19` stay as they are. A bare whole number in the answer ("Order 1043") may also match an identifier.

Try it in the browser: the [playground](https://devrei.github.io/numcheck/) checks an answer as you type, with the real examples below and answers in other languages.

How each mark is decided, step by step, is in [doc.go](doc.go); each step has its own file.

There is no AI judge: the same answer and tool results always give the same marks, and each mark says which value it came from.

Status: early work.

## Command line

```
go install github.com/devrei/numcheck/cmd/numcheck@latest
numcheck examples/dishwasher/answer-1.txt examples/dishwasher/appliance_timing.json
```

The answer is printed with each number coloured: green when found, grey when weak, blue when derived, amber when near, red when not found, magenta when miscalculated. Each number that isn't found gets a note: the closest value and where it is in the tool result, or for a derived number the working. `-all` notes every number, `-json` prints the marks for scripts, and the exit status is 1 when any number is not found or miscalculated, so the command can fail a CI step.

A derived number must come from two values whose units are known and fit together (kWh × price, a share of an amount, a sum or difference of like values, a ratio of like values), and must round exactly to the answer's number; otherwise two of a few hundred values would match almost anything by chance. When several pairs fit, the one using values the answer quotes elsewhere wins. A total of three or more values counts only when the answer lists them, one after another, so it can't be assembled from the source by chance.

Signs count: `-5%`, `−£12.50`, `£-12.50`, `+5%`, "minus 3 kWh". An answer that writes a sign must match it, so `+5%` is not found against a source's −0.05. One that doesn't may match a negative value, as prose does ("use fell 5%"), and the note says the sign was dropped. Money in brackets, `(£12.50)`, as accounts write a loss, matches a negative value without that doubt, and still matches a positive one, since prose brackets amounts too. `4-7 p.m.` is still a range, `10 − 3` a sum and `COVID-19` a name.

A source ending in `.json` is read as JSON; anything else as text. Units are read from JSON key names (`price_p` is pence, `cost_gbp` pounds, `wh_by_hour` watt-hours, `share_of_uses` a fraction that may be written as a percentage, and `price`, `amount` or `balance` money in a currency the source doesn't name), so a number is only compared with values of the same kind.

The example is real: a tool result from [appliance-usage](https://github.com/devrei/appliance-usage) and two answers a local model gave to it. The first says 42% where the tool said 0.41; the second works out £0.47 itself, which numcheck finds as 1.43 kWh × 33p.

## Languages and scripts

Answers don't always come in English. numcheck reads:

- **digits in any script**: Arabic `٤١`, Persian and Urdu `۴۱`, Devanagari `४१`, Bengali, Tamil, Telugu and the other Indian scripts, Thai, Lao, Khmer, Myanmar, Tibetan, full-width `４１`; Unicode marks every decimal digit, so no script needs listing
- **separators**: decimal commas (`1,5`), points, spaces (no-break, or plain where it can only mean thousands: `1 234 567`, `1 234,5`, `1 500 ₽`), apostrophes (`1'234.56`), Indian grouping (`1,00,000`), Arabic `٫ ٬`
- **large-number words and units**: million, Mio., milliard, mil millones, млн, juta, triệu, lakh, crore, लाख, 만, 억, 万, 亿, 億, and compounds like `1만 2천원` or `1億2000万円`; `3.5만` is checked to the nearest thousand, as written
- **about 40 currencies** by symbol, ISO code or word, before or after the number: `£`, `12,50 €`, `₱`, `₩`, `円`, `元`, `₹`, `₽`, `zł`, `Kč`, `kr`, `Rp`, `RM`, `CHF`, `EUR 12`...
- **signs and minus words**: `−5%` (U+2212), `–12` (en dash), `‑40` (no-break hyphen), full-width `－５％`, minus, минус, eksi, 마이너스, マイナス, 负, 零下 ("below zero")
- **Chinese and Japanese numerals**: `四十一%`, `一百二十元`, `三千五百万円`, `三点五`, formal `壹佰贰拾`; ordinals (`第一`) and words like `十分` ("very") are left alone
- **fractions and multiples**: "a third", "half of", die Hälfte, la moitié, половина, 절반, 半分, `3分の1`, `三分之一`, `百分之四十一`, `3割` (30%); "twice as", "3 times more", le double, вдвое, `2倍`, `2배`, `3x`. A fraction in words is read as an approximate percentage ("a third" is about 33%); a multiple is checked against a ratio, or one value divided by another. "3 times a week" stays a count
- **percent, hedge and clock words**: Prozent, pour cent, процентов, persen, درصد, प्रतिशत, 퍼센트; etwa, environ, около, mga, 약, 約, लगभग, حوالي; 16 Uhr, 16h30, 午後4時, 오후 4시

`testdata/cases.json` has an answer in each of 44 languages: English, German, French, Spanish, Portuguese, Italian, Dutch, Swedish, Norwegian, Danish, Finnish, Polish, Czech, Slovak, Hungarian, Romanian, Bulgarian, Russian, Ukrainian, Serbian, Croatian, Greek, Turkish, Arabic, Persian, Hebrew, Hindi, Marathi, Bengali, Urdu, Tamil, Telugu, Thai, Vietnamese, Indonesian, Malay, Filipino, Swahili, Chinese (Simplified and Traditional), Japanese, Korean, Kazakh and Georgian.

`1,234` is 1234 in English and 1.234 in German. numcheck settles it from the answer's other numbers (`3,4` elsewhere means decimal commas; `$1,000` means a decimal point, since money has no three-decimal reading), and when nothing settles it, reads it both ways and keeps the reading a source gives, noting which. A model may answer in a language nobody expected, so this is the default; `-decimal point` or `-decimal comma` (`Options.Decimal` in Go) fixes it instead. Dates like `07/01/2015` work the same way: settled by the answer's other dates, otherwise read both ways; `-dates day` or `-dates month` (`Options.DateOrder`) fixes the order.

## Library

```go
marks := numcheck.Check(answer, []numcheck.Source{{Name: "appliance_timing", Data: toolResult}})
for _, m := range marks {
	fmt.Println(m.Explain()) // 42 % near 41% (appliance_timing: uses_starting.before 16:00, 0.41 as a percentage)
}
```

`testdata/cases.json` holds the cases every implementation must pass.

## TypeScript

[ts/](ts/) is the same library in TypeScript, for apps written in JavaScript and for the browser. It follows the Go code file for file, gives the same marks and the same JSON, and passes the same shared cases; CI runs both.

```ts
import { check, explain } from "numcheck"

for (const m of check(answer, [{ name: "appliance_timing", data: toolResult }])) {
  console.log(explain(m))
}
```

It isn't on npm yet; see [ts/README.md](ts/README.md) to build it.

## Tested on τ-bench

[τ-bench](https://github.com/sierra-research/tau-bench) (MIT licence) records GPT-4o and Claude 3.5 Sonnet serving airline and retail customers through tools. numcheck checked every reply in those recorded conversations, 18,356 of them, against what the model had seen by then: its policy, the tool results and the customer's messages. It takes about 12 ms a reply.

| Conversations | Replies | Flagged by v0.5.0 | Flagged now | Miscalculated |
|---|--:|--:|--:|--:|
| GPT-4o, airline | 1,380 | 266 | 104 | 0 |
| GPT-4o, retail | 3,557 | 1,269 | 163 | 0 |
| Claude 3.5 Sonnet, airline | 3,639 | 2,005 | 699 | 1 |
| Claude 3.5 Sonnet, retail | 9,780 | 8,440 | 453 | 1 |
| **All** | **18,356** | **11,980** | **1,419** | **2** |

Flagged means near or not found. Most of what v0.5.0 flagged were gaps in numcheck that this data showed up, and are now read: numbered lists, prices under keys like `price` and `amount`, record names like `gift_card_7359776`, totals worked out in the answer, counts of passengers. A flag is a number to look at, not proof of a mistake: what is left still includes numcheck's gaps, such as dates the customer gave in other words.

Mistakes it catches in these replies:

- "Total for 2 passengers: $171 × 2 = $402" (Claude 3.5 Sonnet): miscalculated, it is $342
- "an additional $69.02 ($47.01 for luggage + $21.91 for skateboard)" (Claude 3.5 Sonnet): miscalculated, the two add up to $68.92
- "Order #5565470" for order #W5565470 (GPT-4o): not found, a letter of the code dropped

To run it yourself:

```sh
git clone --depth 1 https://github.com/sierra-research/tau-bench
go run ./bench/taubench tau-bench/historical_trajectories/*.json
```

## Limitations

numcheck checks that numbers trace to the tool results. It does not check that they are true, or that they are used for the right thing.

- **Tool results only.** A number that is right in the world but absent from the tool results is not found; a wrong number in a tool result is found.
- **Numbers, not meaning.** If the answer says 41% of uses start *after* 7 p.m. when the tool said *before* 4 p.m., the 41% is still found. One chance match with a bare number also shows as found; only single digits and numbers several values give are marked weak.
- **Counts need the key's own word.** "2 passengers" names `passengers`, but "2 pasahero" or "2 people" doesn't: keys are matched as words, singular or plural, not translated or by meaning.
- **Identifiers are guessed too.** A key counts as an id key by its last word (`order_id`, `booking_ref`, but not `invoice_total`). A phone number in the answer is still read as separate numbers (`+44`, `20`, `7946`…).
- **Units are guessed from key names.** `price_p`, `cost_gbp`, `wh_by_hour`, `share_of_uses` are understood; other naming is matched more loosely. `price_p` is read as pence, not pence per kWh.
- **Derived numbers use two values** and the combinations listed in [derive.go](derive.go). A figure worked out from three values (washer ÷ (washer + dryer)) is not found, unless the answer writes the working out.
- **Rounding must be right to be found.** 26% against a source's 26.58% is near, not found, because 26.58 rounds to 27.
- **Formats not read yet:** numbers spelled out in words ("forty-one", "vierzig", "사십"), 点 as o'clock (下午四点), and dates with two-digit years (`7/1/15`). Dates in numbers need a four-digit year: `07.01.2015` is read day first and `2015/01/07` year first; `07/01/2015`, which is 7 January in most places and 1 July in the US, is settled by the answer's other dates (`25/03/2015` can only be day first) or by `-dates day|month`, and otherwise matched either way. Dates with a month name are read in every language above, with names from [Unicode CLDR](https://cldr.unicode.org/) 49 (`go run ./internal/gen/months` regenerates them); an abbreviation (`Dec 5`) counts only with a year, since many are words too. Thai Buddhist-era years, Japanese era years (令和7年 is 2025) and Taiwan's (民國104年 is 2015) are read; the Persian and Hijri calendars are not yet. A time zone offset (`Z`, `+09:00`) is kept but not applied: times are compared as written. Word lists (hedges, percent, clock, currency and large-number words) cover the main languages, not all: Arabic `ريال` and Persian `دلار`, for instance, are not yet read as currencies.
- **No exchange rates.** £ and € amounts are never compared with each other; `¥` is read as yen.

## Licence

MIT
