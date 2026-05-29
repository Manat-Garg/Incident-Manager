import { Incident } from "../../../types/incident";
import { JiraIntegration, RCAIntegration } from "../types/integrations";

export function mapIncidentToJira(incident: Incident | null): JiraIntegration {
  if (!incident || !incident.jiraUrl) {
    return {
      ticketId: "",
      ticketUrl: "",
      status: "—",
      assignee: "—",
      priority: "—",
      syncStatus: "not_linked",
    };
  }

  const url = incident.jiraUrl;
  const ticketIdMatch = url.match(/browse\/(\w+-\d+)/);
  const ticketId = ticketIdMatch ? ticketIdMatch[1] : url.split("/").pop() ?? "—";

  return {
    ticketId,
    ticketUrl: url,
    status: "Linked",
    assignee: "—",
    priority: "—",
    syncStatus: "synced",
  };
}

export function mapToRCAIntegration(
  isRcaApproved: boolean | null
): RCAIntegration {
  // TODO : map to API later, just a placeholder data for now
  return {
    status: isRcaApproved ? "approved" : "draft",
    isApproved: !!isRcaApproved,
    reviewState: isRcaApproved ? "Reviewed" : "Pending Review",
    approver: null,
    approvedAt: null,
  };
}
