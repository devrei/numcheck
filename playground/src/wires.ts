// Draws the wire between the two panes: from the answer pane's edge, level with the selected
// number, across the gap to the source pane's edge, level with the value it was compared with.
// Wires stay in the gap between the panes so they never cover text. When the panes are stacked
// (narrow screens) there is no gap to draw in, and the highlights alone show the link.

import type { Status } from "numcheck"

export interface Wire {
  from: Element
  to: Element
  status: Status
  /** Drawn dashed: the closest value for a number not found. */
  dashed?: boolean
}

const svgNS = "http://www.w3.org/2000/svg"

export function drawWires(svg: SVGSVGElement, answerPane: Element, sourcePane: Element, clip: Element, wires: Wire[]): void {
  svg.replaceChildren()
  const box = svg.getBoundingClientRect()
  const a = answerPane.getBoundingClientRect()
  const s = sourcePane.getBoundingClientRect()
  if (s.left < a.right) return // stacked

  const view = clip.getBoundingClientRect() // the source pane's scrolling area
  const x1 = a.right - box.left
  const x2 = s.left - box.left
  const bend = (x2 - x1) * 0.55

  for (const w of wires) {
    const f = w.from.getBoundingClientRect()
    const t = w.to.getBoundingClientRect()
    const y1 = f.top + f.height / 2 - box.top
    const inView = t.bottom > view.top && t.top < view.bottom
    const y2 = clamp(t.top + t.height / 2, view.top + 6, view.bottom - 6) - box.top

    const path = document.createElementNS(svgNS, "path")
    path.setAttribute("d", `M${x1},${y1} C${x1 + bend},${y1} ${x2 - bend},${y2} ${x2},${y2}`)
    path.setAttribute("class", `wire ${w.status}${w.dashed || !inView ? " dashed" : ""}`)
    svg.append(path, dot(x1, y1, w.status), dot(x2, y2, w.status))
  }
}

function dot(x: number, y: number, status: Status): SVGCircleElement {
  const c = document.createElementNS(svgNS, "circle")
  c.setAttribute("cx", String(x))
  c.setAttribute("cy", String(y))
  c.setAttribute("r", "4.5")
  c.setAttribute("class", `wire-end ${status}`)
  return c
}

const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi)
