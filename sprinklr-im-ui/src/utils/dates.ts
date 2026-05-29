/**
 * Format a date into a compact started-at display string.
 * Example: "Mar 31, 7:00 AM"
 */
export function formatStartedAt(date: Date): string {
  if (Number.isNaN(date.getTime())) {
    return "-";
  }

  return date.toLocaleString("en-US", {
    hour: "numeric",
    minute: "2-digit",
    hour12: true,
    month: "short",
    day: "numeric",
  });
}
