// numcheck playground: checks the answer against the tool result as you type, with the TypeScript
// library built into numcheck/ (playground/build.sh). Examples are loaded from the repository's own
// files: the real dishwasher answers in examples/, and a few of the shared test cases.

import { check, rewritten, shown } from "./numcheck/index.js"

const $ = (id) => document.getElementById(id)
const answerEl = $("answer"), sourceEl = $("source"), decimalEl = $("decimal"), exampleEl = $("example")
const summaryEl = $("summary"), markedEl = $("marked"), notesEl = $("notes"), sourceNote = $("source-note")

const label = { found: "found", weak: "weak", derived: "derived", near: "near", not_found: "not found" }
const order = ["found", "weak", "derived", "near", "not_found"]

// Examples: [label, how to load it]. The dishwasher answers are real: a local model's answers to
// a tool result from appliance-usage. The others come from testdata/cases.json.
const examples = [
  ["Dishwasher: a misquoted share", () => files("examples/dishwasher/answer-1.txt", "examples/dishwasher/appliance_timing.json")],
  ["Dishwasher: a cost worked out", () => files("examples/dishwasher/answer-2.txt", "examples/dishwasher/appliance_timing.json")],
  ["German: a wrong share", () => testCase("language: German, a wrong share")],
  ["Japanese: a wrong cost", () => testCase("language: Japanese, a wrong cost")],
  ["Arabic digits", () => testCase("language: Arabic")],
  ["Chinese numerals and fractions", () => testCase("words: Chinese numerals and parts")],
  ["Negative numbers", () => testCase("signs: negative changes")],
]

async function files(answerPath, sourcePath) {
  const [answer, source] = await Promise.all([answerPath, sourcePath].map((p) => fetch(p).then((r) => r.text())))
  let pretty = source.trim()
  try { pretty = JSON.stringify(JSON.parse(pretty), null, 2) } catch {} // the example files are compact
  return { answer: answer.trim(), source: pretty }
}

let cases
async function testCase(name) {
  cases ??= fetch("testdata/cases.json").then((r) => r.json()).then((f) => f.cases)
  const c = (await cases).find((c) => c.name === name)
  return { answer: c.answer, source: JSON.stringify(c.sources[0].data, null, 2) }
}

/** The tool result as a numcheck source: JSON when it parses, plain text otherwise. */
function readSource(text) {
  const t = text.trim()
  if (t === "") return { sources: [], note: "" }
  try {
    return { sources: [{ name: "tool", data: JSON.parse(t) }], note: "read as JSON" }
  } catch (e) {
    return { sources: [{ name: "tool", text: t }], note: `not valid JSON (${e.message}), so read as text` }
  }
}

const esc = (s) => s.replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c])

function render() {
  const answer = answerEl.value
  const { sources, note } = readSource(sourceEl.value)
  sourceNote.textContent = note
  const marks = check(answer, sources, { decimal: decimalEl.value })

  if (answer.trim() === "") {
    summaryEl.innerHTML = `<span class="empty">Paste an answer to check its numbers.</span>`
    markedEl.innerHTML = notesEl.innerHTML = ""
    return
  }

  // Summary: how many numbers, and how many of each status (statuses with none left out, except
  // found and not found, which are always worth seeing).
  const count = Object.fromEntries(order.map((s) => [s, marks.filter((m) => m.status === s).length]))
  summaryEl.innerHTML = `<b>${marks.length} ${marks.length === 1 ? "number" : "numbers"}</b>` + order
    .filter((s) => count[s] > 0 || s === "found" || s === "not_found")
    .map((s) => `<span class="count ${s}">${count[s]} ${label[s]}</span>`).join("")

  // The answer, each number marked and numbered.
  let html = "", at = 0
  marks.forEach((m, i) => {
    if (m.start < at) return
    html += esc(answer.slice(at, m.start)) +
      `<a class="num ${m.status}" href="#n${i + 1}" data-i="${i}" title="${label[m.status]}">` +
      `${esc(answer.slice(m.start, m.end))}<sup>${i + 1}</sup></a>`
    at = m.end
  })
  markedEl.innerHTML = html + esc(answer.slice(at))

  notesEl.innerHTML = marks.map((m, i) =>
    `<li id="n${i + 1}" class="${m.status}" data-i="${i}"><span class="n">${i + 1}</span>` +
    `<span class="text">${esc(m.text.trim())}</span><span class="status"><span class="pill ${m.status}">${label[m.status]}</span></span>` +
    `<span class="detail">${detail(m)}</span></li>`).join("")
}

/** What a note says about a number: the value it was compared with, where that sits in the tool
 * result, and how it was rewritten; for a derived number, the working. */
function detail(m) {
  if (!m.match) return `<span class="where">nothing to compare it with</span>`
  const where = (v) => `<b>${esc(v.path || v.source)}</b>`
  let main, place
  if (m.status === "derived") {
    main = `${esc(m.match.working)} = ${esc(shown(m))}`
    place = `${where(m.match)} ${esc(m.match.op)} ${where(m.match.with)}`
  } else {
    main = m.status === "found" ? "" : m.status === "weak" ? esc(weakWhy(m)) :
      (m.status === "not_found" ? "closest " : "") + esc(shown(m))
    place = where(m.match)
  }
  const how = [rewritten(m.match)]
  if (m.ambiguous && m.other) how.push(`read as ${m.value}; could also be ${m.other.value}`)
  if (m.words) how.push(`“${m.text.trim()}” read as ${shown({ ...m, match: { ...m.match, as: m.value } })}`)
  return (main ? main + " " : "") + `<span class="where">in ${place}</span>` +
    how.filter(Boolean).map((h) => `<span class="how">${esc(h)}</span>`).join("")
}

const weakWhy = (m) => m.weak_because === "given by several values" ? `given by ${m.places} values` : m.weak_because

// Pointing at a number in the answer lights up its note, and the other way round.
function light(e, on) {
  const i = e.target.closest("[data-i]")?.dataset.i
  if (i === undefined) return
  document.querySelectorAll(`[data-i="${i}"]`).forEach((el) => el.classList.toggle("on", on))
}
for (const el of [markedEl, notesEl]) {
  el.addEventListener("mouseover", (e) => light(e, true))
  el.addEventListener("mouseout", (e) => light(e, false))
}

let timer
const later = () => { clearTimeout(timer); timer = setTimeout(render, 120) }
answerEl.addEventListener("input", later)
sourceEl.addEventListener("input", later)
decimalEl.addEventListener("change", render)

exampleEl.innerHTML = examples.map(([name], i) => `<option value="${i}">${esc(name)}</option>`).join("") +
  `<option value="">Your own</option>`
exampleEl.addEventListener("change", () => load(exampleEl.value))
for (const el of [answerEl, sourceEl]) el.addEventListener("input", () => { exampleEl.value = "" })

async function load(i) {
  if (i === "") return
  const { answer, source } = await examples[i][1]()
  answerEl.value = answer
  sourceEl.value = source
  render()
}
load("0")
