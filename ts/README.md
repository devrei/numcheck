# numcheck for TypeScript

Checks every number in an AI answer against the tool results the model was given. This is the TypeScript version of [numcheck](https://github.com/devrei/numcheck), a Go library; both give the same marks, and both must pass the shared cases in [testdata/cases.json](../testdata/cases.json).

```ts
import { check, explain } from "numcheck"

const marks = check(answer, [{ name: "appliance_timing", data: toolResult }])
for (const m of marks) {
  console.log(explain(m)) // 42 % near 41% (appliance_timing: uses_starting.before 16:00, 0.41 as a percentage)
}
```

Each mark is the number as written (`text`, `value`, `kind`, `unit`...) with a `status` (`found`, `weak`, `derived`, `near` or `not_found`) and the source value it was compared with (`match`). `JSON.stringify(marks)` gives the same JSON as the Go command's `-json`, except that `start` and `end` count UTF-16 units, as JavaScript strings do, where Go counts bytes.

`check(answer, sources, { decimal: "comma" })` fixes how `1,234` is read; the default, `"auto"`, works it out from the answer.

No dependencies; runs in Node 18 or later and in current browsers.

The code follows the Go library file for file: [index.ts](src/index.ts) lists the steps and where each one lives. How marks are decided, the languages read and the limits are described in the [main README](../README.md).

## Development

```
npm install
npm test           # unit tests and the shared cases
npm run typecheck
npm run build      # dist/, for publishing
```

Node 22.18 or later runs the `.ts` files directly; `npm run build` is only needed to publish.
