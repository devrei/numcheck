// The five marks numcheck gives, in the order the page lists them.

import type { Status } from "numcheck"

export const statuses: Status[] = ["found", "weak", "derived", "near", "not_found"]

export const label: Record<Status, string> = {
  found: "found",
  weak: "weak",
  derived: "derived",
  near: "near",
  not_found: "not found",
}

/** Statuses that trace back to the tool result; near and not found are the ones to look at. */
export const traced = (s: Status): boolean => s === "found" || s === "weak" || s === "derived"
