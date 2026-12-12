// The playground's examples, loaded from the repository's own files: two real answers a local
// model gave to an appliance-usage tool result (examples/dishwasher), and some of the shared test
// cases (testdata/cases.json) that the Go and TypeScript libraries both pass.

export interface Example {
  title: string
  /** One short line under the title. */
  about: string
  answer: string
  source: string
}

interface Spec {
  title: string
  about: string
  load: () => Promise<{ answer: string; source: string }>
}

interface TestCase {
  name: string
  answer: string
  sources: { name: string; data?: unknown; text?: string }[]
}

const specs: Spec[] = [
  { title: "Misquoted share", about: "Real model answer · English", load: () => files("examples/dishwasher/answer-1.txt", "examples/dishwasher/appliance_timing.json") },
  { title: "Cost worked out", about: "Real model answer · English", load: () => files("examples/dishwasher/answer-2.txt", "examples/dishwasher/appliance_timing.json") },
  { title: "A wrong sum", about: "Real model answer · τ-bench", load: () => testCase("τ-bench: a sum worked out wrongly") },
  { title: "A wrong share", about: "German · decimal comma", load: () => testCase("language: German, a wrong share") },
  { title: "A wrong cost", about: "Japanese · yen", load: () => testCase("language: Japanese, a wrong cost") },
  { title: "Korean", about: "만 and 원", load: () => testCase("language: Korean") },
  { title: "Filipino", about: "Pesos and percentages", load: () => testCase("language: Filipino") },
  { title: "Numerals and parts", about: "Chinese numerals · fractions", load: () => testCase("words: Chinese numerals and parts") },
  { title: "Negative changes", about: "Signs and “fell by”", load: () => testCase("signs: negative changes") },
  { title: "Order codes", about: "Identifiers · not quantities", load: () => testCase("identifiers: order codes are compared as codes") },
]

let cases: Promise<TestCase[]> | undefined

/** Every shared test case; loaded once. */
export function testCases(): Promise<TestCase[]> {
  cases ??= fetch("testdata/cases.json").then((r) => r.json()).then((f: { cases: TestCase[] }) => f.cases)
  return cases
}

export async function loadExamples(): Promise<Example[]> {
  return Promise.all(specs.map(async (s) => ({ title: s.title, about: s.about, ...(await s.load()) })))
}

async function files(answerPath: string, sourcePath: string): Promise<{ answer: string; source: string }> {
  const [answer, source] = await Promise.all([answerPath, sourcePath].map((p) => fetch(p).then((r) => r.text())))
  return { answer: answer.trim(), source: pretty(source) }
}

async function testCase(name: string): Promise<{ answer: string; source: string }> {
  const c = (await testCases()).find((c) => c.name === name)
  if (!c) throw new Error(`no test case named ${name}`)
  const s = c.sources[0]
  return { answer: c.answer, source: s.text ?? JSON.stringify(s.data, null, 2) }
}

/** The example files are compact JSON; the source pane draws it laid out anyway, but the text
 * box shows it too, so lay it out here as well. */
function pretty(text: string): string {
  try { return JSON.stringify(JSON.parse(text), null, 2) } catch { return text.trim() }
}
