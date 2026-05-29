import { Incident, IncidentDetailApi } from "../../../types/incident";
import { formatStartedAt } from "../../../utils/dates";
import { normalizeAffectedUsers } from "../../../utils/formatters";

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

  return {
    id: api.id,
    title: api.title,
    description: api.description,
    severity: api.severity,
    state: api.current_state ?? "",
    rca_approved: api.rca_approved ?? false,
    created_at: api.created_at,
    updated_at: api.updated_at,
    bridgeUrl: api.metadata?.bridge?.name || "",
    importantUrls: api.metadata?.important_urls || [],
    attachments: [],
    jiraUrl: api.tickets?.[0]?.external_url || "",
    participants: [],
    displayId: api.display_id,
    service: api.service ?? rawMeta.service as string | undefined,
    team: api.team ?? rawAssignment.team_id as string | undefined ?? rawMeta.team as string | undefined,
    affectedUsers,
  };
}

export type DashboardIncident = {
  id: string;
  title: string;
  displayId: string;
  severity: string;
  status: string;
  service: string;
  team: string;
  startedAt: string;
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
    service: incident.service ?? "-",
    team: incident.team ?? "-",
    startedAt: formatStartedAt(new Date(incident.created_at || incident.updated_at)),
    affectedUsers: incident.affectedUsers ?? "",
    info: infoFromStatus(status),
  };
}
