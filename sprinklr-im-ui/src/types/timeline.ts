export interface TimelineEntry {
  id: string;
  content: string;
  title?: string;
  entry_type: string;
  author_id: string;
  created_at: string;
}

export interface CreateTimelineEntryRequest {
  content: string;
  entry_type: string;
  metadata?: Record<string, unknown>;
  timestamp: string;
}

export interface TimelineResponse {
  entries: TimelineEntry[];
}

export interface SetTimingRequest {
  key: string;
  recorded_at: string;
  note?: string;
}

export interface Timing {
  key: string;
  label: string;
  recorded_at: string;
}

export interface TimingsResponse {
  timings: Timing[];
}
