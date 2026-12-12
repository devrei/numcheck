// Says in plain words what numcheck found for one number: a sentence, where in the tool result it
// looked, and how it rewrote the value to compare. Used by the detail card and the list.

import type { Mark } from "numcheck"
import { gives, rewritten, shown } from "numcheck"

export interface Description {
  /** "The tool result says 41%; the answer's 42% is close but not a rounding of it." */
  sentence: string
  /** The paths compared with: one, or two or more for a derived number. */
  paths: string[]
  /** How values were rewritten or the number was read: "0.41 as a percentage". */
  notes: string[]
}

export function describe(m: Mark): Description {
  const text = m.text.trim()
  if (m.equation && m.status === "miscalculated") {
    return { sentence: `The answer works out ${m.equation.working} as ${text}, but it comes to ${gives(m)}.`, paths: [], notes: [] }
  }
  if (m.equation && m.status === "derived") {
    return { sentence: `Worked out in the answer: ${m.equation.working} = ${text}.`, paths: [], notes: [] }
  }
  if (!m.match) {
    const sentence = m.role === "identifier"
      ? "No code in the tool result matches it."
      : "Nothing in the tool result to compare it with."
    return { sentence, paths: [], notes: [] }
  }

  const value = shown(m)
  const paths = [m.match.path || "the text"]
  for (const w of [m.match.with, ...(m.match.more ?? [])]) if (w) paths.push(w.path || "the text")

  const notes: string[] = []
  const how = rewritten(m.match)
  if (how) notes.push(how)
  if (m.ambiguous && m.other) notes.push(`read as ${m.value}; could also be ${m.other.value}`)
  if (m.words) notes.push(`“${text}” read as ${shown({ ...m, match: { ...m.match, as: m.value } })}`)
  if (m.equation?.holds) notes.push(`the answer works it out: ${m.equation.working} = ${text}`)

  return { sentence: sentence(m, text, value), paths, notes }
}

function sentence(m: Mark, text: string, value: string): string {
  if (m.match?.how === "as an identifier") {
    // A code names something, so it is the same code or a different one; there is no rounding.
    return m.status === "near"
      ? `One character off ${value}: a different code, or a typo.`
      : `The tool result names ${value}.`
  }
  if (m.match?.how === "the number in an identifier") {
    return `The tool result names ${value}; the answer gives only its number.`
  }
  if (m.kind === "time" && m.status === "near" && m.match) {
    // A time is a position on the clock: say how far off it is, not how it rounds.
    const d = Math.abs(m.value - m.match.as) % 24
    const minutes = Math.round(Math.min(d, 24 - d) * 60)
    return `${minutes} minute${minutes === 1 ? "" : "s"} from ${value}: close, but not the same time.`
  }
  switch (m.status) {
    case "found":
      return `The tool result gives ${value}.`
    case "weak":
      return m.weak_because === "given by several values"
        ? `Found, but ${m.places} values give it, so it proves little.`
        : `Found, but it proves little: ${m.weak_because}.`
    case "derived":
      return m.match?.more?.length
        ? `The answer lists values that add up to it: ${m.match.working} = ${value}.`
        : `No single value gives it, but two do: ${m.match?.working} = ${value}.`
    case "near":
      return `Close to ${value}, but ${text} isn't a rounding of it.`
    case "not_found":
      return `Not in the tool result. The closest value is ${value}.`
    case "miscalculated":
      return `The answer's sum is wrong.` // described above, with its equation
  }
}
