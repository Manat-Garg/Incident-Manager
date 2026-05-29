import { TimelineEntry } from "../../../../types/timeline";

export function groupEntriesByDate(entries: TimelineEntry[]): Map<string, TimelineEntry[]> {
  const groups = new Map<string, TimelineEntry[]>();

  for (const entry of entries) {
    const date = new Date(entry.created_at).toLocaleDateString();
    const existing = groups.get(date) ?? [];
    existing.push(entry);
    groups.set(date, existing);
  }

  return groups;
}
