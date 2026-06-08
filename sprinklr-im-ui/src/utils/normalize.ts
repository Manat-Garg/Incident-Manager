import type { ImportantUrlRecord } from "../types/incident";
import type { StateTimingRecord, StateTiming } from "../types/timeline";
import type { Attachment } from "../types/attachment";

/**
 * Normalize important URLs from the backend response.
 *
 * Priority:
 * 1. Normalized important_url_records[] (new backend shape)
 * 2. Normalized important_urls[] (array of objects)
 * 3. metadata.important_urls (legacy string array)
 *
 * Always returns a flat string[] for UI consumption.
 */
export type NormalizedImportantUrl = {
  id: string;
  title: string;
  url: string;
};

/**
 * Normalize important URLs from the backend response.
 *
 * Priority:
 * 1. Normalized important_url_records[] (new backend shape) — preserves name/title
 * 2. Normalized important_urls[] (array of objects)
 * 3. metadata.important_urls (legacy string array) — derives title from URL
 *
 * Returns {id, title, url}[] for UI consumption.
 */
export function normalizeImportantUrls(
  records?: ImportantUrlRecord[],
  urlObjects?: Array<{ url?: string; title?: string }>,
  legacyUrls?: string[]
): NormalizedImportantUrl[] {
  if (records && records.length > 0) {
    return records.map((r) => ({
      id: r.id,
      title: r.title || deriveTitleFromUrl(r.url),
      url: r.url,
    })).filter((u) => u.url);
  }
  if (urlObjects && urlObjects.length > 0) {
    return urlObjects.map((o, i) => ({
      id: `url-obj-${i}`,
      title: o.title || deriveTitleFromUrl(o.url || ""),
      url: o.url || "",
    })).filter((u) => u.url);
  }
  if (legacyUrls && legacyUrls.length > 0) {
    return legacyUrls.filter(Boolean).map((url, i) => ({
      id: `legacy-url-${i}`,
      title: deriveTitleFromUrl(url),
      url,
    }));
  }
  return [];
}

export function deriveTitleFromUrl(url: string): string {
  try {
    const u = new URL(url);
    return u.hostname.replace(/^www\./, "");
  } catch {
    return url;
  }
}

/**
 * Normalize state timing records into the Timing[] shape the UI expects.
 *
 * Priority:
 * 1. StateTimingRecord[] (new backend shape) — derive key from state name
 * 2. Existing Timing[] from /timings endpoint (legacy)
 *
 * Returns Timing[] compatible with existing lifecycle calculations.
 */
export function normalizeStateTimings(
  records?: StateTimingRecord[]
): StateTiming[] {
  if (records && records.length > 0) {
    return records.map((r) => ({
      key: r.state,
      label: r.state,
      recorded_at: r.entered_at,
    }));
  }
  return [];
}

/**
 * Convert StateTimingRecord[] into lifecycle timestamps keyed by state name.
 * Used by lifecycle calculations when backend returns normalized records.
 */
export function stateTimingsToLifecycleTimestamps(
  records: StateTimingRecord[],
  createdAt: string | undefined
): Record<string, string | null> {
  const result: Record<string, string | null> = {};
  for (const record of records) {
    result[record.state] = record.entered_at;
  }
  if (createdAt && Object.keys(result).length === 0) {
    return { _initial: createdAt };
  }
  return result;
}

/**
 * Normalize attachments from the backend response.
 *
 * Priority:
 * 1. Structured Attachment[] from /attachments endpoint (preferred)
 * 2. metadata.extended_details.attachments (legacy)
 *
 * Always returns a consistent Attachment[] shape.
 */
export function normalizeAttachments(
  structured?: Attachment[],
  legacyAttachments?: Array<{ name?: string; url?: string }>
): Attachment[] {
  if (structured && structured.length > 0) {
    return structured.map((a) => ({
      id: a.id,
      file_name: a.file_name || a.name || "",
      size: a.size || 0,
      content_type: a.content_type || "",
      uploaded_at: a.uploaded_at || "",
      uploaded_by: a.uploaded_by,
      url: a.url,
      name: a.name,
      path: a.path,
      incident_id: a.incident_id,
    }));
  }

  if (legacyAttachments && legacyAttachments.length > 0) {
    return legacyAttachments.map((a, i) => ({
      id: `legacy-attachment-${i}`,
      file_name: a.name || "unknown",
      size: 0,
      content_type: "",
      uploaded_at: "",
      url: a.url,
      name: a.name,
    }));
  }

  return [];
}
