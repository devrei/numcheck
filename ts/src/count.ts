// Part of step 5: counts. Port of count.go. "2 passengers" is seldom a value in the tool result: it
// is how many entries a list there has, `"passengers": [{…}, {…}]`. So each list and object in a
// source gives its size as a value with role "count". A size matches only a whole number that the
// answer follows with the list's name, singular or plural ("1 passenger", "2 passengers"); a bare "2"
// never does, so sizes add no chance matches. The name is the whole key: "2 passengers" doesn't name
// "saved_passengers", the people a user may book for, but "2 saved passengers" does. It must be the
// word the key uses: "2 pasahero" doesn't name "passengers".

import type { MarkState } from "./check.ts"
import type { Num } from "./extract.ts"
import type { Source, Value } from "./source.ts"
import { keyWords } from "./source.ts"

/** The words after a number, up to two: "passengers" in "2 passengers", "checked bags". */
const nounRe = /^[  ]+(\p{L}+)(?:[  ]+(\p{L}+))?/u

/** Records the words after each plain whole number, for counts. */
export function withNouns(text: string, ns: Num[]): void {
  for (const n of ns) {
    if (n.kind !== "plain" || n.unit !== "" || n.decimals !== 0 || n.value < 0) continue
    const m = nounRe.exec(text.slice(n.end))
    if (m) n.nouns = [m[1]!.toLowerCase(), (m[2] ?? "").toLowerCase()]
  }
}

/** The size of every list and object in a source below its top level. */
export function counts(s: Source): Value[] {
  const out: Value[] = []
  const walk = (path: string, v: unknown): void => {
    const add = (size: number) => {
      if (path !== "" && size > 0) out.push({ source: s.name, path, value: size, kind: "plain", role: "count", iso: "", unit: "", text: "" })
    }
    if (Array.isArray(v)) {
      add(v.length)
      v.forEach((e, i) => walk(`${path}[${i}]`, e))
    } else if (v !== null && typeof v === "object") {
      const keys = Object.keys(v).sort() // in a fixed order, as sourceValues gives them
      add(keys.length)
      for (const k of keys) walk(path === "" ? k : `${path}.${k}`, (v as Record<string, unknown>)[k])
    }
  }
  walk("", s.data)
  return out
}

/** The words of the key a list's path ends with, lower case: "saved", "passengers" for
 * "user.saved_passengers". An entry of a list, "passengers[0]", has no name of its own: [] for it. */
function listName(path: string): string[] {
  const last = path.slice(path.lastIndexOf(".") + 1)
  if (last.endsWith("]")) return []
  return keyWords(last).map((w) => w.toLowerCase())
}

/** Whether the words after a number name a list: its one word, either of them ("2 checked
 * passengers"), or its two words in order ("2 saved passengers"). */
function names(nouns: [string, string], name: string[]): boolean {
  if (name.length === 1) return sameNoun(nouns[0], name[0]!) || sameNoun(nouns[1], name[0]!)
  if (name.length === 2) return nouns[0] === name[0] && sameNoun(nouns[1], name[1]!)
  return false
}

/** Whether two lower-case words are one noun, singular or plural: "passenger" and "passengers",
 * "address" and "addresses", "entry" and "entries". */
function sameNoun(a: string, b: string): boolean {
  if (a === "" || b === "") return false
  if (a.length > b.length) [a, b] = [b, a]
  return a === b || b === a + "s" || b === a + "es" || (a.endsWith("y") && b === a.slice(0, -1) + "ies")
}

/** Marks numbers that name a list's size, where nothing gave them or gave them only weakly. */
export function markCounts(marks: MarkState[], sizes: Value[]): MarkState[] {
  return marks.map((m) => {
    if ((m.status !== "not_found" && m.status !== "near" && m.status !== "weak") || m.nouns[0] === "" || m.role !== "" || m.other || m.value !== Math.trunc(m.value)) return m
    const c = sizes.find((c) => c.value === m.value && names(m.nouns, listName(c.path)))
    if (!c) return m
    return { ...m, status: "found", match: { ...c, as: c.value, how: "as the number of entries", unsigned: false }, ambiguous: false, places: 0, weak_because: "", confidence: "", doubts: [] }
  })
}
