/**
 * Canonical mapping between display status labels and raw workflow states.
 * This is the single source of truth — used by both the filter query builder
 * and the status_counts aggregator so they can never diverge.
 *
 * Raw states (from sprinklr_workflow.yaml):
 *   investigating · mitigating · monitoring · resolved · closed
 */

export const DISPLAY_TO_RAW_STATES: Record<string, string[]> = {
  Investigating: ["investigating", "mitigating"],
  Pending:       ["monitoring"],
  Resolved:      ["resolved", "closed"],
  // "Active" has no raw state in the current workflow — filter returns 0
  Active:        [],
};

/**
 * Map a raw current_state value to its display label.
 * Mirrors the statusFromState logic in apiToView.ts.
 */
export function rawStateToDisplayLabel(state: string): string {
  const s = state.toLowerCase().replace(/[\s_-]+/g, "");
  if (s === "open" || s === "active")                              return "Active";
  if (s === "investigating" || s === "mitigating" || s === "inprogress") return "Investigating";
  if (s === "resolved" || s === "closed")                         return "Resolved";
  return "Pending";
}

/**
 * Convert a display label to a comma-separated list of raw states
 * suitable for the ?state= query param.
 * Returns undefined when label is "All" or has no raw states.
 */
export function displayLabelToStateParam(label: string): string | undefined {
  if (!label || label === "All") return undefined;
  const raw = DISPLAY_TO_RAW_STATES[label];
  // Known grouped display label → its raw states.
  if (raw) return raw.length === 0 ? undefined : raw.join(",");
  // Otherwise treat the value as a raw workflow state name (from the workflow
  // config) and pass it straight through to the ?state= query param.
  return label;
}

/**
 * Build a lookup map from raw workflow state name → human label,
 * using the workflow config states. Falls back to a title-cased
 * version of the raw name when no label is provided.
 */
export function buildStateLabelMap(
  states: { name: string; label?: string }[]
): Record<string, string> {
  const map: Record<string, string> = {};
  for (const s of states) {
    map[s.name] = s.label || titleCase(s.name);
  }
  return map;
}

function titleCase(value: string): string {
  if (!value) return value;
  return value
    .replace(/[_-]+/g, " ")
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

/**
 * Resolve a raw workflow state to its display label using a label map,
 * falling back to a title-cased version of the raw state.
 */
export function stateLabel(
  state: string,
  labels: Record<string, string>
): string {
  if (!state) return "—";
  return labels[state] ?? titleCase(state);
}

/**
 * Aggregate a raw status_counts map (keyed by current_state) into
 * display-label counts.
 */
export function aggregateStatusCounts(
  raw: Record<string, number>
): Record<string, number> {
  const out: Record<string, number> = {
    Active: 0,
    Investigating: 0,
    Pending: 0,
    Resolved: 0,
  };
  for (const [state, count] of Object.entries(raw)) {
    const label = rawStateToDisplayLabel(state);
    out[label] = (out[label] ?? 0) + count;
  }
  return out;
}
