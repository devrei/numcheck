// The card under the two panes: the selected number, its mark, and what numcheck found.

import type { Mark } from "numcheck"
import { describe } from "./describe.ts"
import { esc } from "./dom.ts"
import { label } from "./status.ts"

/** How much a traced number proves: a three-step meter, the level, and the doubts behind it. */
function confidenceHTML(m: Mark): string {
  if (!m.confidence) return ""
  const filled = { high: 3, medium: 2, low: 1 }[m.confidence]
  const bars = [1, 2, 3].map((k) => `<span class="${k <= filled ? "on" : ""}"></span>`).join("")
  const doubts = m.doubts?.length ? ` · ${esc(m.doubts.join("; "))}` : ""
  return `<p class="detail-confidence confidence-${m.confidence}">` +
    `<span class="meter" aria-hidden="true">${bars}</span>${m.confidence} confidence${doubts}</p>`
}

export function detailHTML(marks: Mark[], i: number): string {
  const m = marks[i]
  if (!m) return `<p class="detail-empty">${marks.length === 0 ? "No numbers in this answer yet." : "Pick a number in the answer."}</p>`
  const d = describe(m)
  const paths = d.paths.map((p) => `<code>${esc(p)}</code>`).join(d.paths.length > 1 ? (m.match?.op ? ` ${esc(m.match.op)} ` : " and ") : "")
  return `
    <div class="detail-head">
      <span class="detail-count">${i + 1} of ${marks.length}</span>
      <span class="detail-num ${m.status}">${esc(m.text.trim())}</span>
      <span class="pill ${m.status}">${label[m.status]}</span>
    </div>
    <div class="detail-body">
      <p class="detail-sentence">${esc(d.sentence)}</p>
      ${d.paths.length ? `<p class="detail-where">${m.status === "not_found" ? "closest in" : "in"} ${paths}</p>` : ""}
      ${d.notes.map((n) => `<p class="detail-note">${esc(n)}</p>`).join("")}
      ${confidenceHTML(m)}
    </div>
    <div class="detail-step">
      <button type="button" data-step="-1" aria-label="Previous number" ${i === 0 ? "disabled" : ""}>←</button>
      <button type="button" data-step="1" aria-label="Next number" ${i === marks.length - 1 ? "disabled" : ""}>→</button>
    </div>`
}
