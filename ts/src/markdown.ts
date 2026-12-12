// Step 1, continued: skip numbers that are markup, not claims. Port of markdown.go.
//
// AI answers are often Markdown, and a numbered list's "1." "2." "3." count the list's items; they
// say nothing about the tool result. They are list markers as CommonMark defines them: one to nine
// digits at the start of a line, then "." or ")", then a space or the line's end. A heading or quote
// may come first ("## 2. Returns", "> 1. …"), and so may bold or italic marks ("**1.** …").
//
// They are left out before numbers are read, but after dates (positions.ts): "2015. január 7." at
// the start of a line is a Hungarian date, not item 2015.

type Span = [start: number, end: number]

/** A list marker; group 1 is its number and delimiter. */
const listMarkerRe = /^[ \t]*(?:[>#][>#]*[ \t]*)?(?:[*_]{1,3})?(\d{1,9}[.)])(?:[*_]{1,3})?(?:[ \t]|$)/dgmu

/** The spans of the list markers in text. */
export function listMarkers(text: string): Span[] {
  return [...text.matchAll(listMarkerRe)].map((m) => m.indices![1]! as Span)
}
