import {
  Incident,
  IncidentDetailApi,
  ImportantUrlRecord,
  IntegrationJobRecord,
} from "../../../types/incident";
import type { DashboardActiveIncident } from "../../../types/dashboard";
import type { StateTimingRecord } from "../../../types/timeline";
import type { Note } from "../../../types/note";
import { formatStartedAt } from "../../../utils/dates";
import { normalizeAffectedUsers } from "../../../utils/formatters";
import { normalizeImportantUrls, normalizeAttachments } from "../../../utils/normalize";

export function mapIncidentDetailApiToIncident(api: IncidentDetailApi): Incident {
  const raw = api as unknown as Record<string, unknown>;
  const rawMeta = (api.metadata ?? {}) as unknown as Record<string, unknown>;
  const rawAssignment = (raw.assignment ?? {}) as Record<string, unknown>;

  const affectedUsers = normalizeAffectedUsers(
    raw.affected_users as number | string | undefined ??
    raw.affectedUsers as number | string | undefined ??
    rawMeta.affected_users as number | string | undefined ??
    rawMeta.affectedUsers as number | string | undefined
  );

  // Normalize important URLs: prefer new records, fallback to metadata objects, then legacy strings
  const importantUrlRecords = api.important_urls as ImportantUrlRecord[] | undefined;
  const metaUrls = api.metadata?.important_urls as Array<{ url?: string; title?: string }> | string[] | undefined;
  let urlObjects: Array<{ url?: string; title?: string }> | undefined;
  let legacyUrls: string[] | undefined;
  if (Array.isArray(metaUrls) && metaUrls.length > 0) {
    if (typeof metaUrls[0] === "string") {
      legacyUrls = metaUrls as string[];
    } else {
      urlObjects = metaUrls as Array<{ url?: string; title?: string }>;
    }
  }
  const importantUrls = normalizeImportantUrls(importantUrlRecords, urlObjects, legacyUrls);

  // Normalize attachments: prefer structured, fallback to metadata
  const legacyAttachments = (rawMeta.extended_details as Record<string, unknown> | undefined)?.attachments as Array<{ name?: string; url?: string }> | undefined;
  const attachments = normalizeAttachments([], legacyAttachments);

  const stateTimingRecords = api.state_timing_records as StateTimingRecord[] | undefined;
  const notes = api.notes as Note[] | undefined;
  const integrationJobs = api.integration_jobs as IntegrationJobRecord[] | undefined;

  return {
    id: api.id,
    title: api.title,
    description: api.description,
    severity: api.severity,
    // The list endpoint returns `state`; the detail endpoint returns `current_state`.
    state: api.current_state ?? (raw["state"] as string | undefined) ?? "",
    rca_approved: api.rca_approved ?? false,
    created_at: api.created_at,
    updated_at: api.updated_at,
    bridgeUrl: api.metadata?.bridge?.name || "",
    importantUrls,
    importantUrlRecords: importantUrlRecords ?? [],
    stateTimingRecords: stateTimingRecords ?? [],
    notes: notes ?? [],
    attachments,
    jiraUrl: api.tickets?.[0]?.external_url || "",
    participants: [],
    displayId: api.display_id,
    service: api.service ?? rawMeta.service as string | undefined,
    team: api.team ?? rawAssignment.team_id as string | undefined ?? rawMeta.team as string | undefined,
    affectedUsers,
    integrationJobs: integrationJobs ?? [],
    oncallStatus: integrationStatusFor(integrationJobs ?? [], "pagerduty", "notification.trigger"),
  };
}

function integrationStatusFor(
  jobs: IntegrationJobRecord[],
  provider: string,
  typePrefix: string
): Incident["oncallStatus"] {
  const matching = jobs.filter((job) => job.provider === provider && job.type.startsWith(typePrefix));
  if (matching.length === 0) return "not_linked";
  if (matching.some((job) => job.status === "failed")) return "failed";
  if (matching.some((job) => job.status === "pending" || job.status === "running")) return "pending";
  return "synced";
}

export type DashboardIncident = {
  id: string;
  title: string;
  displayId: string;
  severity: string;
  /** Bucketed status label (Active/Investigating/Pending/Resolved) — legacy. */
  status: string;
  /** Raw workflow state (e.g. "mitigating") — source of truth for the status pill. */
  currentState: string;
  service: string;
  team: string;
  startedAt: string;
  createdAt: string;
  updatedAt: string;
  affectedUsers: string;
  info: string;
};

function statusFromState(state: string): string {
  const normalized = state.toLowerCase().replace(/[\s_-]+/g, "");

  if (normalized === "open" || normalized === "active") {
    return "Active";
  }

  if (normalized === "investigating" || normalized === "mitigating" || normalized === "inprogress") {
    return "Investigating";
  }

  if (normalized === "resolved" || normalized === "closed") {
    return "Resolved";
  }

  return "Pending";
}

function infoFromStatus(status: string): string {
  return status === "Resolved" ? "Closed" : "Open";
}

export function toDashboardIncident(incident: Incident): DashboardIncident {
  const status = statusFromState(incident.state || "");

  return {
    id: incident.id,
    title: incident.title || "Untitled Incident",
    displayId: incident.displayId ?? "INC-UNKNOWN",
    severity: incident.severity || "SEV3",
    status,
    currentState: incident.state || "",
    service: incident.service ?? "-",
    team: incident.team ?? "-",
    startedAt: formatStartedAt(new Date(incident.created_at || incident.updated_at)),
    createdAt: incident.created_at || incident.updated_at || "",
    updatedAt: incident.updated_at || incident.created_at || "",
    affectedUsers: incident.affectedUsers ?? "",
    info: infoFromStatus(status),
  };
}

/**
 * Map a dashboard "active incident" summary (from /api/dashboard) into the
 * same DashboardIncident view-model used by the incidents list, so both
 * pages can render the one shared IncidentsTable.
 */
export function activeIncidentToDashboardIncident(
  inc: DashboardActiveIncident
): DashboardIncident {
  const status = statusFromState(inc.current_state || "");

  return {
    id: inc.id,
    title: inc.title || "Untitled Incident",
    displayId: inc.display_id ?? "INC-UNKNOWN",
    severity: inc.severity || "SEV3",
    status,
    currentState: inc.current_state || "",
    service: inc.service ?? "-",
    team: inc.team ?? "-",
    startedAt: formatStartedAt(new Date(inc.created_at || inc.updated_at)),
    createdAt: inc.created_at || inc.updated_at || "",
    updatedAt: inc.updated_at || inc.created_at || "",
    affectedUsers: "",
    info: infoFromStatus(status),
  };
}
