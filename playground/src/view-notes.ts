// The list of every number in the answer, under the trace. Each row selects its number.

import type { Mark } from "numcheck"
import { describe } from "./describe.ts"
import { esc } from "./dom.ts"
import { label } from "./status.ts"

export function notesHTML(marks: Mark[]): string {
  return marks.map((m, i) => {
    const d = describe(m)
    return `<li><button type="button" class="note ${m.status}" data-i="${i}">
      <span class="note-n">${i + 1}</span>
      <span class="note-text">${esc(m.text.trim())}</span>
      <span class="pill ${m.status}">${label[m.status]}</span>
      <span class="note-sentence">${esc(d.sentence)}</span>
    </button></li>`
  }).join("")
}
