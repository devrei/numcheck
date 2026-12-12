# numcheck

[![Tests](https://github.com/devrei/numcheck/actions/workflows/tests.yml/badge.svg)](https://github.com/devrei/numcheck/actions/workflows/tests.yml)

Checks every number in an AI answer against the tool results the model was given.

Each number in the answer is marked:

- **found**: it matches a value in the tool results, allowing for the rounding the answer shows
- **weak**: found, but proves little: a bare single digit, or a bare number several values give ("It ran 3 times": most tool results hold a 3 somewhere)
- **derived**: no value gives it, but two do: 1.43 kWh × 33p = £0.47
- **near**: it is close to a value but doesn't match it
- **not found**: nothing in the tool results is close; the nearest value is reported

![numcheck run on two real answers: in the first, 42% is marked near because the tool said 0.41; in the second, £0.47 is marked derived: the model worked it out as 1.43 kWh × 33p](docs/screenshot.png)

How each mark is decided, step by step, is in [doc.go](doc.go); each step has its own file.

There is no AI judge: the same answer and tool results always give the same marks, and each mark says which value it came from.

Status: early work.

## Command line

```
go install github.com/devrei/numcheck/cmd/numcheck@latest
numcheck examples/dishwasher/answer-1.txt examples/dishwasher/appliance_timing.json
```

The answer is printed with each number coloured: green when found, grey when weak, blue when derived, amber when near, red when not found. Each number that isn't found gets a note: the closest value and where it is in the tool result, or for a derived number the working. `-all` notes every number, `-json` prints the marks for scripts, and the exit status is 1 when any number is not found, so the command can fail a CI step.

A derived number must come from two values whose units are known and fit together (kWh × price, a share of an amount, a sum or difference of like values, a ratio of like values), and must round exactly to the answer's number; otherwise two of a few hundred values would match almost anything by chance. When several pairs fit, the one using values the answer quotes elsewhere wins.

A source ending in `.json` is read as JSON; anything else as text. Units are read from JSON key names (`price_p` is pence, `cost_gbp` pounds, `wh_by_hour` watt-hours, `share_of_uses` a fraction that may be written as a percentage), so a number is only compared with values of the same kind.

The example is real: a tool result from [appliance-usage](https://github.com/devrei/appliance-usage) and two answers a local model gave to it. The first says 42% where the tool said 0.41; the second works out £0.47 itself, which numcheck finds as 1.43 kWh × 33p.

## Number formats

Answers don't always come in English, so numcheck reads:

- decimal commas and other thousands separators: `1,5`, `1.234,56`, `1 234,56` (no-break space), `1'234.56`, Indian `1,00,000`
- currency symbols and ISO codes before or after the number: `£12`, `12,50 €`, `₱1,250`, `12,000원`, `₹`, `¥`, `R$`, `EUR 12`, `12 USD`
- a percent sign before the number, as in Turkish: `%41`

`1,234` is 1234 in English and 1.234 in German. numcheck settles it from the answer's other numbers (`3,4` elsewhere means decimal commas), and when nothing settles it, reads it both ways and keeps the reading a source gives, noting which. A model may answer in a language nobody expected, so this is the default; `-decimal point` or `-decimal comma` (`Options.Decimal` in Go) fixes it instead.

## Library

```go
marks := numcheck.Check(answer, []numcheck.Source{{Name: "appliance_timing", Data: toolResult}})
for _, m := range marks {
	fmt.Println(m.Explain()) // 42 % near 41% (appliance_timing: uses_starting.before 16:00, 0.41 as a percentage)
}
```

`testdata/cases.json` holds the cases every implementation must pass.

## Licence

MIT
