// Small DOM helpers shared by the playground's views.

/** The element with this id; throws if the page doesn't have it, so a typo fails loudly. */
export function byId<T extends HTMLElement = HTMLElement>(id: string): T {
  const el = document.getElementById(id)
  if (!el) throw new Error(`#${id} is missing from the page`)
  return el as T
}

/** The first element under root matching selector; throws if there is none. */
export function find<T extends Element = HTMLElement>(root: ParentNode, selector: string): T {
  const el = root.querySelector<T>(selector)
  if (!el) throw new Error(`${selector} is missing`)
  return el
}

const entities: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }

/** Text made safe to put inside HTML, attributes included. */
export const esc = (s: string): string => s.replace(/[&<>"]/g, (c) => entities[c] ?? c)

/** Whether the visitor asked for less motion. */
export const reducedMotion = (): boolean => matchMedia("(prefers-reduced-motion: reduce)").matches
