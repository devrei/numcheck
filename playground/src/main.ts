// numcheck playground: wires the page together. The header's small trace (hero.ts), the example
// picker, the score, the full trace (trace.ts) and the list of every number. All checking is done
// in the browser by the TypeScript library, imported as "numcheck" (see the import map in index.html).

import type { DateOrder, Decimal, Mark } from "numcheck"
import { byId, esc } from "./dom.ts"
import type { Example } from "./examples.ts"
import { loadExamples, testCases } from "./examples.ts"
import { startHero } from "./hero.ts"
import { Trace } from "./trace.ts"
import { notesHTML } from "./view-notes.ts"
import { barHTML, countByStatus, scoreHTML } from "./view-score.ts"
import { check } from "numcheck"
import { readSource } from "./source-read.ts"

const scoreEl = byId("score")
const notesEl = byId("notes")
const notesCount = byId("notes-count")
const examplesEl = byId("examples")
const decimalEl = byId<HTMLSelectElement>("decimal")
const datesEl = byId<HTMLSelectElement>("dates")
const editEl = byId<HTMLButtonElement>("edit")

startHero(byId("hero-trace"))

const trace = new Trace(byId("trace"), {
  onCheck: (marks: Mark[]) => {
    scoreEl.innerHTML = scoreHTML(marks)
    notesEl.innerHTML = notesHTML(marks)
    notesCount.textContent = String(marks.length)
  },
  onSelect: (i: number) => {
    for (const el of notesEl.querySelectorAll(".note")) el.classList.toggle("on", el.getAttribute("data-i") === String(i))
  },
})

notesEl.addEventListener("click", (e) => {
  const i = (e.target as Element).closest<HTMLElement>("[data-i]")?.dataset.i
  if (i === undefined) return
  trace.select(Number(i))
  trace.root.scrollIntoView({ behavior: "smooth", block: "center" })
})

decimalEl.addEventListener("change", () => trace.setDecimal(decimalEl.value as Decimal))
datesEl.addEventListener("change", () => trace.setDateOrder(datesEl.value as DateOrder))

function setEditing(on: boolean): void {
  trace.edit(on)
  editEl.textContent = on ? "Show the trace" : "Edit the text"
  editEl.setAttribute("aria-pressed", String(on))
}
editEl.addEventListener("click", () => setEditing(!trace.editing))

// Examples: one card each, with a small bar of its marks, and a last card for your own text.
const examples = await loadExamples()

function cardHTML(ex: Example, i: number): string {
  const read = readSource(ex.source)
  const marks = check(ex.answer, read.sources)
  return `<button type="button" class="example" data-ex="${i}" aria-pressed="false">
    <span class="example-title">${esc(ex.title)}</span>
    <span class="example-about">${esc(ex.about)}</span>
    ${barHTML(countByStatus(marks), marks.length)}
  </button>`
}

examplesEl.innerHTML = examples.map(cardHTML).join("") +
  `<button type="button" class="example example-own" data-ex="own" aria-pressed="false">
    <span class="example-title">Your own</span>
    <span class="example-about">Paste an answer and its tool result</span>
  </button>`

function choose(which: string): void {
  for (const el of examplesEl.querySelectorAll(".example")) el.setAttribute("aria-pressed", String(el.getAttribute("data-ex") === which))
  if (which === "own") {
    trace.set("", "")
    setEditing(true)
    return
  }
  const ex = examples[Number(which)]
  if (!ex) return
  setEditing(false)
  trace.set(ex.answer, ex.source)
}

examplesEl.addEventListener("click", (e) => {
  const which = (e.target as Element).closest<HTMLElement>("[data-ex]")?.dataset.ex
  if (which !== undefined) choose(which)
})

choose("0")

// The header's count of shared test cases comes from the file itself.
byId("case-count").textContent = String((await testCases()).length)
