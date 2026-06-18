/**
 * Title-priority ranked search for incidents.
 *
 * Matching is case-insensitive across title, display id, service and team,
 * but results are RANKED so that the strongest title matches float to the top:
 *
 *   1. title starts with the query        (highest)
 *   2. title contains the query
 *   3. display id starts with / contains
 *   4. service or team contains the query  (lowest)
 *
 * Items that don't match at all are filtered out. Ties preserve the original
 * order (stable sort).
 */
export type SearchableIncident = {
  title?: string;
  displayId?: string;
  service?: string;
  team?: string;
};

function scoreIncident(item: SearchableIncident, term: string): number {
  const title = (item.title ?? "").toLowerCase();
  const displayId = (item.displayId ?? "").toLowerCase();
  const service = (item.service ?? "").toLowerCase();
  const team = (item.team ?? "").toLowerCase();

  if (title.startsWith(term)) return 100;
  if (title.includes(term)) return 80;
  if (displayId.startsWith(term)) return 60;
  if (displayId.includes(term)) return 50;
  if (service.includes(term)) return 30;
  if (team.includes(term)) return 20;
  return 0;
}

export function rankedIncidentSearch<T extends SearchableIncident>(
  items: T[],
  query: string
): T[] {
  const term = query.trim().toLowerCase();
  if (!term) return items;

  return items
    .map((item, index) => ({ item, index, score: scoreIncident(item, term) }))
    .filter((entry) => entry.score > 0)
    .sort((a, b) => (b.score - a.score) || (a.index - b.index))
    .map((entry) => entry.item);
}
