// Runs testdata/cases.json, the cases every implementation must pass (cases_test.go in Go).

import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import { test } from "node:test"
import { check, explain } from "../src/index.ts"
import type { Source, Status } from "../src/index.ts"

interface Case {
  name: string
  answer: string
  sources: Source[]
  /** Every number in the answer, in order; text may be left out when it is plain from the answer. */
  expect: { text?: string; status: Status }[]
}

const file: { cases: Case[] } = JSON.parse(readFileSync(new URL("../../testdata/cases.json", import.meta.url), "utf8"))

for (const c of file.cases) {
  test(c.name, () => {
    const marks = check(c.answer, c.sources)
    const got = marks.map(explain)
    assert.equal(marks.length, c.expect.length, `got ${marks.length} numbers, want ${c.expect.length}:\n${got.join("\n")}`)
    c.expect.forEach((e, i) => {
      const m = marks[i]
      const ok = (!e.text || m.text.trim() === e.text) && m.status === e.status
      assert.ok(ok, `#${i}: got ${got[i]}; want ${JSON.stringify(e.text ?? "")} ${e.status}`)
    })
  })
}
