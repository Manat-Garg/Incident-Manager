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

/** Normalized state timing record from backend */
export interface StateTimingRecord {
  id: string;
  incident_id: string;
  state: string;
  entered_at: string;
  exited_at?: string;
  duration_seconds?: number;
  created_at: string;
  updated_at: string;
}

/** Response shape for state timing records */
export interface StateTimingsResponse {
  state_timings: StateTimingRecord[];
}

/** Normalized timing entry for UI lifecycle calculations */
export interface StateTiming {
  key: string;
  label: string;
  recorded_at: string;
}
