// The score above the trace: how many numbers trace back, a bar split by mark, and a count of each.

import type { Mark, Status } from "numcheck"
import { label, statuses, traced } from "./status.ts"

export function countByStatus(marks: Mark[]): Record<Status, number> {
  const count = Object.fromEntries(statuses.map((s) => [s, 0])) as Record<Status, number>
  for (const m of marks) count[m.status]++
  return count
}

export function scoreHTML(marks: Mark[]): string {
  if (marks.length === 0) return `<p class="score-empty">No numbers to check yet. Paste an answer that has some.</p>`
  const count = countByStatus(marks)
  const good = marks.filter((m) => traced(m.status)).length
  const look = marks.length - good
  return `
    <div class="score-main">
      <p class="score-figure"><b>${good}</b> of ${marks.length}</p>
      <p class="score-words">numbers trace back to the tool result.
        ${look === 0 ? "Nothing to check." : `<strong>${look} ${look === 1 ? "needs" : "need"} a second look.</strong>`}</p>
    </div>
    ${barHTML(count, marks.length)}
    <ul class="score-legend">
      ${statuses.filter((s) => count[s] > 0).map((s) => `<li class="${s}"><b>${count[s]}</b> ${label[s]}</li>`).join("")}
    </ul>`
}

/** A bar split into one segment per status, sized by count. */
export function barHTML(count: Record<Status, number>, total: number): string {
  return `<div class="score-bar" aria-hidden="true">` +
    statuses.filter((s) => count[s] > 0).map((s) => `<span class="${s}" style="flex:${count[s] / total}"></span>`).join("") +
    `</div>`
}
