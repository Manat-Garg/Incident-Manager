export type IncidentSummaryResponse = {
  incident_id: string;
  version?: number;
  status?: string;
  generated_at?: string;
  summary?: Record<string, unknown> | null;
  summary_json?: Record<string, unknown> | null;
};
