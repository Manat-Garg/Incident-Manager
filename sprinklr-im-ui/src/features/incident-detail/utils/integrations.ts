import { Incident } from "../../../types/incident";
import { JiraIntegration, RCAIntegration } from "../types/integrations";

export function mapIncidentToJira(incident: Incident | null): JiraIntegration {
  if (!incident || !incident.jiraUrl) {
    const jiraJobs = incident?.integrationJobs?.filter((job) => job.provider === "jira") ?? [];
    const failedJob = jiraJobs.find((job) => job.status === "failed");
    const pendingJob = jiraJobs.find((job) => job.status === "pending" || job.status === "running");

    return {
      ticketId: "",
      ticketUrl: "",
      status: failedJob ? failedJob.last_error || "Sync failed" : pendingJob ? "Queued" : "—",
      assignee: "—",
      priority: "—",
      syncStatus: failedJob ? "failed" : pendingJob ? "pending" : "not_linked",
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
