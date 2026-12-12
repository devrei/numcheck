// The trace: an answer and its tool result side by side, with one number selected at a time. The
// selected number and the value it was compared with light up, and a wire joins them across the gap.
// Used twice: the small one in the header and the playground's full one, which can also switch its
// panes to text boxes for editing.

import type { DateOrder, Decimal, Mark } from "numcheck"
import { check } from "numcheck"
import { esc, find } from "./dom.ts"
import { readSource } from "./source-read.ts"
import { answerHTML } from "./view-answer.ts"
import { detailHTML } from "./view-detail.ts"
import { jsonHTML } from "./view-json.ts"
import type { Wire } from "./wires.ts"
import { drawWires } from "./wires.ts"

export interface TraceOptions {
  /** The small version: no detail card, no editing. */
  compact?: boolean
  /** Called with the marks each time the answer is checked again. */
  onCheck?: (marks: Mark[]) => void
  /** Called when the selected number changes; -1 for none. */
  onSelect?: (i: number) => void
}

export const MAX_ANSWER_LENGTH = 50_000
export const MAX_SOURCE_LENGTH = 250_000

const bounded = (value: string, max: number): string => value.slice(0, max)

const template = (compact: boolean): string => `
  <div class="panes">
    <section class="pane pane-answer" aria-label="AI answer">
      <header class="pane-head"><span class="pane-title">AI answer</span></header>
      <div class="pane-body answer-body"></div>
      ${compact ? "" : `<textarea class="pane-edit answer-edit" maxlength="${MAX_ANSWER_LENGTH}" spellcheck="false" placeholder="The answer the model gave" hidden></textarea>`}
    </section>
    <section class="pane pane-source" aria-label="Tool result">
      <header class="pane-head"><span class="pane-title">Tool result</span><small class="source-note"></small></header>
      <pre class="pane-body source-body"></pre>
      ${compact ? "" : `<textarea class="pane-edit source-edit" maxlength="${MAX_SOURCE_LENGTH}" spellcheck="false" placeholder="The tool result the model was given: JSON, or plain text" hidden></textarea>`}
    </section>
    <svg class="wires" aria-hidden="true"></svg>
  </div>
  ${compact ? "" : `<div class="detail" aria-live="polite"></div>`}`

export class Trace {
  marks: Mark[] = []
  selected = -1
  editing = false

  private answer = ""
  private source = ""
  private decimal: Decimal = "auto"
  private dateOrder: DateOrder = "auto"
  /** The lit number and values; values also carry the number's status class while lit. */
  private lit: Element[] = []

  private readonly answerPane: HTMLElement
  private readonly sourcePane: HTMLElement
  private readonly answerBody: HTMLElement
  private readonly sourceBody: HTMLElement
  private readonly sourceNote: HTMLElement
  private readonly svg: SVGSVGElement
  private readonly detail: HTMLElement | null
  private readonly answerEdit: HTMLTextAreaElement | null
  private readonly sourceEdit: HTMLTextAreaElement | null

  readonly root: HTMLElement
  private readonly options: TraceOptions

  constructor(root: HTMLElement, options: TraceOptions = {}) {
    this.root = root
    this.options = options
    root.classList.add("trace")
    root.classList.toggle("compact", !!options.compact)
    root.innerHTML = template(!!options.compact)
    this.answerPane = find(root, ".pane-answer")
    this.sourcePane = find(root, ".pane-source")
    this.answerBody = find(root, ".answer-body")
    this.sourceBody = find(root, ".source-body")
    this.sourceNote = find(root, ".source-note")
    this.svg = find<SVGSVGElement>(root, ".wires")
    this.detail = root.querySelector(".detail")
    this.answerEdit = root.querySelector(".answer-edit")
    this.sourceEdit = root.querySelector(".source-edit")
    this.listen()
  }

  /** Checks a new answer and tool result, and selects the number most worth a look. */
  set(answer: string, source: string): void {
    this.answer = bounded(answer, MAX_ANSWER_LENGTH)
    this.source = bounded(source, MAX_SOURCE_LENGTH)
    if (this.answerEdit) this.answerEdit.value = this.answer
    if (this.sourceEdit) this.sourceEdit.value = this.source
    this.run()
    this.select(firstToLookAt(this.marks))
  }

  setDecimal(decimal: Decimal): void {
    this.decimal = decimal
    this.run()
    this.select(Math.min(this.selected, this.marks.length - 1))
  }

  setDateOrder(order: DateOrder): void {
    this.dateOrder = order
    this.run()
    this.select(Math.min(this.selected, this.marks.length - 1))
  }

  /** Switches both panes between the trace and text boxes. */
  edit(on: boolean): void {
    this.editing = on
    this.root.classList.toggle("is-editing", on)
    for (const el of [this.answerBody, this.sourceBody]) el.hidden = on
    for (const el of [this.answerEdit, this.sourceEdit]) if (el) el.hidden = !on
    if (on) this.answerEdit?.focus()
    else this.select(firstToLookAt(this.marks))
    this.draw()
  }

  /** Selects number i: lights it and its value(s), scrolls the value into view, draws the wire. */
  select(i: number, scroll = true): void {
    this.selected = this.marks[i] ? i : -1
    for (const el of this.lit) {
      el.classList.remove("on")
      if (el.classList.contains("j-v")) el.classList.remove("found", "weak", "derived", "near", "not_found", "miscalculated")
    }
    this.lit = []

    const m = this.marks[this.selected]
    if (m) {
      const num = this.answerBody.querySelector(`[data-i="${this.selected}"]`)
      if (num) { num.classList.add("on"); this.lit.push(num) }
      for (const k of m.equation?.operands ?? []) { // the numbers of a sum the answer writes out
        const op = this.answerBody.querySelector(`[data-i="${k}"]`)
        if (op) { op.classList.add("on"); this.lit.push(op) }
      }
      const values = this.valuesFor(m)
      for (const v of values) { v.classList.add("on", m.status); this.lit.push(v) }
      if (scroll && values[0]) this.scrollSource(values[0])
    }
    if (this.detail) this.detail.innerHTML = detailHTML(this.marks, this.selected)
    this.options.onSelect?.(this.selected)
    this.draw()
  }

  step(by: number): void {
    const next = this.selected + by
    if (this.marks[next]) this.select(next)
  }

  /** Redraws the wire, after a resize or a scroll. */
  draw(): void {
    const m = this.marks[this.selected]
    const num = m && !this.editing ? this.answerBody.querySelector(`[data-i="${this.selected}"]`) : null
    const wires: Wire[] = num && m ? this.valuesFor(m).map((to) => ({ from: num, to, status: m.status, dashed: m.status === "not_found" })) : []
    drawWires(this.svg, this.answerPane, this.sourcePane, this.sourceBody, wires)
  }

  private run(): void {
    const read = readSource(this.source)
    this.marks = this.answer.trim() === "" ? [] : check(this.answer, read.sources, { decimal: this.decimal, dateOrder: this.dateOrder })
    this.answerBody.innerHTML = this.answer.trim() === ""
      ? `<span class="pane-empty">Paste an answer to check its numbers.</span>`
      : answerHTML(this.answer, this.marks)
    this.sourceBody.innerHTML = read.json ? jsonHTML(read.json.data) : esc(this.source.trim())
    this.sourceNote.textContent = read.note
    this.lit = []
    this.options.onCheck?.(this.marks)
  }

  /** The source values a mark was compared with: one, or two or more for a derived number. */
  private valuesFor(m: Mark): Element[] {
    if (!m.match) return []
    const paths = [m.match.path]
    for (const w of [m.match.with, ...(m.match.more ?? [])]) if (w) paths.push(w.path)
    return paths.flatMap((p) => {
      const el = p === "" ? null : this.sourceBody.querySelector(`[data-path="${CSS.escape(p)}"]`)
      return el ? [el] : []
    })
  }

  /** Scrolls the source pane, and only it, so the value sits in the middle. */
  private scrollSource(value: Element): void {
    const body = this.sourceBody
    const v = value.getBoundingClientRect()
    const b = body.getBoundingClientRect()
    const top = body.scrollTop + (v.top - b.top) - body.clientHeight / 2 + v.height / 2
    body.scrollTo({ top: Math.max(0, top) })
  }

  private listen(): void {
    const pick = (e: Event): number => Number((e.target as Element).closest<HTMLElement>("[data-i]")?.dataset.i ?? -1)

    // A number in the answer: point at it or focus it to select it.
    this.answerBody.addEventListener("mouseover", (e) => { const i = pick(e); if (i >= 0 && i !== this.selected) this.select(i) })
    this.answerBody.addEventListener("focusin", (e) => { const i = pick(e); if (i >= 0 && i !== this.selected) this.select(i) })
    this.answerBody.addEventListener("click", (e) => { const i = pick(e); if (i >= 0) this.select(i) })

    // A value in the tool result: click it to select the first number compared with it.
    this.sourceBody.addEventListener("click", (e) => {
      const path = (e.target as Element).closest<HTMLElement>("[data-path]")?.dataset.path
      if (path === undefined) return
      const i = this.marks.findIndex((m) => m.match?.path === path || m.match?.with?.path === path)
      if (i >= 0) this.select(i, false)
    })

    this.detail?.addEventListener("click", (e) => {
      const by = (e.target as Element).closest<HTMLElement>("[data-step]")?.dataset.step
      if (by) this.step(Number(by))
    })
    this.root.addEventListener("keydown", (e) => {
      if (this.editing || (e.target as Element).closest("textarea, select")) return
      if (e.key === "ArrowRight") { this.step(1); e.preventDefault() }
      if (e.key === "ArrowLeft") { this.step(-1); e.preventDefault() }
    })

    // Editing: check again as the visitor types, a moment after they stop.
    let timer = 0
    const later = (): void => {
      clearTimeout(timer)
      timer = window.setTimeout(() => {
        this.answer = bounded(this.answerEdit?.value ?? this.answer, MAX_ANSWER_LENGTH)
        this.source = bounded(this.sourceEdit?.value ?? this.source, MAX_SOURCE_LENGTH)
        if (this.answerEdit) this.answerEdit.value = this.answer
        if (this.sourceEdit) this.sourceEdit.value = this.source
        this.run()
        this.select(firstToLookAt(this.marks), false)
      }, 150)
    }
    this.answerEdit?.addEventListener("input", later)
    this.sourceEdit?.addEventListener("input", later)

    this.sourceBody.addEventListener("scroll", () => this.draw(), { passive: true })
    new ResizeObserver(() => this.draw()).observe(this.root)
  }
}

/** The number most worth a look: the first miscalculated, else not found, else near, else the first. */
export function firstToLookAt(marks: Mark[]): number {
  for (const s of ["miscalculated", "not_found", "near"] as const) {
    const i = marks.findIndex((m) => m.status === s)
    if (i >= 0) return i
  }
  return marks.length > 0 ? 0 : -1
}
