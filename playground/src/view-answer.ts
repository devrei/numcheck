// Draws the answer with each number as a button marked by its status and numbered in order.

import type { Mark } from "numcheck"
import { esc } from "./dom.ts"
import { label } from "./status.ts"

export function answerHTML(answer: string, marks: Mark[]): string {
  let html = ""
  let at = 0
  marks.forEach((m, i) => {
    if (m.start < at) return // overlapping marks: the first one wins
    const text = answer.slice(m.start, m.end)
    html += esc(answer.slice(at, m.start)) +
      `<button type="button" class="num ${m.status}" data-i="${i}" aria-label="${esc(`${text.trim()}: ${label[m.status]}`)}">` +
      `${esc(text)}<sup aria-hidden="true">${i + 1}</sup></button>`
    at = m.end
  })
  return html + esc(answer.slice(at))
}
