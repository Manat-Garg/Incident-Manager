/**
 * Payload for transitioning an incident to a new workflow state.
 * The backend owns validation, timeline entries, and audit logging.
 * Frontend sends only the target state.
 */
export type UpdateIncidentStatusPayload = {
  state: string;
  note?: string;
};

/**
 * Payload for recording a lifecycle timing event.
 */
export type UpdateIncidentLifecyclePayload = {
  key: string;
  recordedAt: string;
  note?: string;
};

/**
 * Generic update result returned by all section-specific update helpers.
 */
export type IncidentUpdateResult<T = unknown> = {
  success: boolean;
  incident?: T;
  error?: Error;
};
