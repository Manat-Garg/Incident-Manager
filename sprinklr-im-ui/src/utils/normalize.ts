import type { ImportantUrlRecord } from "../types/incident";
import type { StateTimingRecord, Timing } from "../types/timeline";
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
export function normalizeImportantUrls(
  records?: ImportantUrlRecord[],
  urlObjects?: Array<{ url?: string }>,
  legacyUrls?: string[]
): string[] {
  if (records && records.length > 0) {
    return records.map((r) => r.url).filter(Boolean);
  }
  if (urlObjects && urlObjects.length > 0) {
    return urlObjects.map((o) => o.url).filter(Boolean) as string[];
  }
  if (legacyUrls && legacyUrls.length > 0) {
    return legacyUrls.filter(Boolean);
  }
  return [];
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
  records?: StateTimingRecord[],
  existingTimings?: Timing[]
): Timing[] {
  if (records && records.length > 0) {
    return records.map((r) => ({
      key: r.state,
      label: r.state,
      recorded_at: r.entered_at,
    }));
  }
  return existingTimings ?? [];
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
