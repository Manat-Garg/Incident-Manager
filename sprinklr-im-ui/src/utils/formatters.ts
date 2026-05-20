/**
 * Format severity values for display.
 */
export function formatSeverity(severity: string): string {
  return severity.toUpperCase();
}

/**
 * Format incident state for display.
 */
export function formatState(state: string): string {
  return state.replace("_", " ").toUpperCase();
}