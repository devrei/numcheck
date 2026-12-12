// Draws a tool result's JSON with every number and string tagged by its path, written the way the
// library writes paths ("uses_starting.before 16:00", "busiest_hours[0].hour"), so a mark's match
// can find the value it came from. Keys keep their order as written.

import { esc } from "./dom.ts"

const indent = (depth: number): string => "  ".repeat(depth)
const punct = (s: string): string => `<span class="j-p">${s}</span>`

type Scalar = string | number | boolean | null
const isScalar = (v: unknown): v is Scalar => v === null || ["string", "number", "boolean"].includes(typeof v)

export function jsonHTML(data: unknown): string {
  return node(data, "", 0)
}

function node(v: unknown, path: string, depth: number): string {
  if (Array.isArray(v)) return array(v, path, depth)
  if (v !== null && typeof v === "object") return object(v as Record<string, unknown>, path, depth)
  return scalar(v as Scalar, path)
}

/** An array of plain values stays on one line (it wraps), like 24 hourly readings; others nest. */
function array(v: unknown[], path: string, depth: number): string {
  if (v.length === 0) return punct("[]")
  const at = (i: number): string => `${path}[${i}]`
  if (v.every(isScalar)) return punct("[") + v.map((e, i) => scalar(e, at(i))).join(punct(", ")) + punct("]")
  const pad = indent(depth + 1)
  return punct("[") + "\n" + v.map((e, i) => pad + node(e, at(i), depth + 1)).join(punct(",") + "\n") +
    "\n" + indent(depth) + punct("]")
}

function object(v: Record<string, unknown>, path: string, depth: number): string {
  const entries = Object.entries(v)
  if (entries.length === 0) return punct("{}")
  const pad = indent(depth + 1)
  const lines = entries.map(([k, e]) =>
    pad + `<span class="j-k">${esc(JSON.stringify(k))}</span>` + punct(": ") + node(e, path === "" ? k : `${path}.${k}`, depth + 1))
  return punct("{") + "\n" + lines.join(punct(",") + "\n") + "\n" + indent(depth) + punct("}")
}

/** Numbers and strings can hold what an answer quotes, so they carry their path. */
function scalar(v: Scalar, path: string): string {
  const text = esc(JSON.stringify(v))
  if (typeof v === "number") return `<span class="j-v j-n" data-path="${esc(path)}">${text}</span>`
  if (typeof v === "string") return `<span class="j-v j-s" data-path="${esc(path)}">${text}</span>`
  return `<span class="j-l">${text}</span>`
}
