// The six marks numcheck gives, in the order the page lists them.

import type { Status } from "numcheck"

export const statuses: Status[] = ["found", "weak", "derived", "near", "not_found", "miscalculated"]

export const label: Record<Status, string> = {
  found: "found",
  weak: "weak",
  derived: "derived",
  near: "near",
  not_found: "not found",
  miscalculated: "miscalculated",
}

/** Statuses that trace back to the tool result; near, not found and miscalculated are the ones to look at. */
export const traced = (s: Status): boolean => s === "found" || s === "weak" || s === "derived"
