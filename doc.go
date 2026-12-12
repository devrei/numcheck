// Package numcheck checks the numbers in an AI answer against the tool results the model was given.
//
// It is deterministic: no AI judges anything, the same input always gives the same marks, and each
// mark names the source value behind it.
//
// # What is checked, step by step
//
// Check runs these steps in order (see CheckWith in check.go). Each step lives in its own file.
//
//  1. Find the numbers in the answer (extract.go), in any script's digits: ٤١, ४१ and ４１ are 41
//     (normalize.go), and in Chinese and Japanese numerals: 四十一 is 41 (numerals.go), with
//     large-number words and units: "1.5 million", "3 lakh", "3.5만" (scale.go). Fractions and
//     multiples count too: "a third" is about 33%, 3分の1 one third, "twice as" and 2倍 are 2×
//     (fractions.go). A sign before a number is kept: "-5%", "minus 3 kWh" (sign.go).
//     Hedge, percent and clock words count in many languages: "etwa", "약", "Prozent", "16時"
//     (words.go). Each Number records how it is written: its
//     Kind (plain, percent, money, time, date, multiple), unit ("kWh", "£", "p"), the decimals it shows, and
//     whether it is hedged ("about 40%"). Numbers inside words or codes ("A4", "v1.2") are skipped.
//     Codes with three or more digits ("A-1043", "SKU20417", "#1043") are read whole, with Role
//     Identifier: they name something rather than count it (identifiers.go). Dates and times of
//     day get Role Position and their ISO 8601 form ("4 p.m." is 16:00); tool results' ISO
//     date-times ("2025-03-04T14:30:00Z") give a date and a time (positions.go). Dates with a
//     month name in any language numcheck reads ("7 January 2015", "ika-7 ng Enero", "7 มกราคม
//     2558") or written 2015年1月7日 or 令和7年1月7日 are read too, with month names from Unicode
//     CLDR, and so are dates in numbers (dates.go). A numbered list's "1." "2." count the list,
//     not anything in the tool result, and are skipped (markdown.go).
//
//  2. Settle numbers that two languages read differently (decimal.go). "1,234" is 1234 in English
//     and 1.234 in German. The answer's other numbers settle it when they can ("3,4" elsewhere means
//     decimal commas); otherwise both readings go forward to step 4 and the one a source gives wins.
//     Dates like 07/01/2015 (7 January, or 1 July in the US) are settled the same way (dates.go).
//
//  3. List the numbers in each tool result (source.go). Every number in the JSON, with its path
//     ("shares.before"). JSON key names give units where they can: "price_p" holds pence,
//     "cost_gbp" pounds, "wh_by_hour" watt-hours, "share_of_uses" a 0-1 fraction. A key whose last
//     word names things ("order_id", "sku", "postcode") makes its values identifiers, and a bare
//     whole number inside a JSON string ("Room 101") gets Role Either: it may name or count.
//
//  4. Compare each answer number with every source value (convert.go, match.go). A source value
//     may be written differently in the answer: 0.41 as 41%, 47p as £0.47, 1432 Wh as 1.43 kWh;
//     convert.go lists those Conversions. A negative value may also be written without its sign
//     ("fell 5%" for -0.05), unless the answer writes one. match.go then marks the number:
//     Found when a source value, rounded the way the answer rounds, gives it;
//     Near when it is within Tolerance (5%, or 10% when hedged) but not a rounding;
//     NotFound otherwise, naming the closest value.
//     Identifiers are compared only with identifiers (and either values), as the same code with
//     case and separators ignored; a code one typo away is Near. Dates must have the same ISO form;
//     times the same minute, or be within TimeTolerance on the clock to be Near.
//
//  5. Mark weak matches (weak.go). A found number that carries no unit and is a single digit, or
//     that several source values give, is marked Weak: it appears in the tool result, but that
//     proves little ("It ran 3 times": most tool results hold a 3 somewhere).
//
//  6. Look for derived numbers (derive.go). A number not found may be worked out from two source
//     values: 1.43 kWh × 33p = £0.47. Only values with known units, in combinations whose units fit,
//     and only exact roundings count, so chance matches stay rare.
//
//  7. Say how sure each mark is (confidence.go). Found, weak and derived numbers get a Confidence,
//     high, medium or low, with the Doubts behind it: few digits against a value nothing describes,
//     a unit left off, more than one value giving it, a dropped sign, no year. The worst decides.
//
//  8. Check the sums the answer writes out (equation.go): "$1,625 - $1,327 = $298", "$314 ($137 +
//     $177)". The arithmetic is done with the answer's own numbers. A result that agrees, from numbers
//     that all trace, is Derived, worked out in the answer, even through earlier sums; one that
//     disagrees is Miscalculated. Only plain numbers and money, + − × ÷ and brackets count.
//
// Explain (explain.go) turns a Mark into one line of words, and the numcheck command
// (cmd/numcheck) prints a whole answer with its numbers coloured by status.
package numcheck
