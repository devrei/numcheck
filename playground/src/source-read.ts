// Reads the tool result box: JSON when it parses, plain text otherwise.

import type { Source } from "numcheck"

export interface ReadSource {
  sources: Source[]
  /** Parsed JSON, when the text was JSON; the source pane draws it with clickable values. */
  json?: { data: unknown }
  /** Says how the text was read, shown beside the pane's title. */
  note: string
}

export function readSource(text: string): ReadSource {
  const t = text.trim()
  if (t === "") return { sources: [], note: "" }
  try {
    const data: unknown = JSON.parse(t)
    return { sources: [{ name: "tool", data }], json: { data }, note: "JSON" }
  } catch {
    return { sources: [{ name: "tool", text: t }], note: "plain text" }
  }
}
