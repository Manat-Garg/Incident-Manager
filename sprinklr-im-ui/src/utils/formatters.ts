/**
 * Format a numeric affected users count for display.
 */
export function formatAffectedUsers(value: number): string {
  return value.toLocaleString("en-US");
}

/**
 * Normalize an affected users value that may be a number or string.
 */
export function normalizeAffectedUsers(value: number | string | undefined): string {
  if (typeof value === "number") {
    return formatAffectedUsers(value);
  }

  if (typeof value === "string" && value.trim()) {
    const numericValue = Number(value);
    return Number.isNaN(numericValue) ? value : formatAffectedUsers(numericValue);
  }

  return "";
}
