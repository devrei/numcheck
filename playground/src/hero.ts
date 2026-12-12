// The small trace in the header. Its answer is a short made-up one, written so that it shows four
// of the five marks; the library on this page checks it live, like everything else. It steps
// through the numbers on its own until the visitor points at it (and not at all for reduced motion).

import { reducedMotion } from "./dom.ts"
import { Trace } from "./trace.ts"

const answer = "Each cycle uses about 1.43 kWh, so a run costs £0.47. Around 42% of runs start in the morning, and over a year it costs £412."

const source = JSON.stringify({
  per_use_kwh: 1.43,
  price_p: 33,
  uses_starting: { morning: 0.41, evening: 0.33 },
  whole_year: { kwh: 505.2, cost_gbp: 166.7 },
}, null, 2)

export function startHero(root: HTMLElement): Trace {
  const trace = new Trace(root, { compact: true })
  trace.set(answer, source)
  trace.select(0, false)
  if (reducedMotion()) return trace

  const timer = window.setInterval(() => trace.select((trace.selected + 1) % trace.marks.length), 2400)
  const stop = (): void => window.clearInterval(timer)
  root.addEventListener("pointerenter", stop, { once: true })
  root.addEventListener("focusin", stop, { once: true })
  return trace
}
