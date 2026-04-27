import { Incident } from "../types/incident";

export const mockIncidents: Incident[] = [
  {
    id: "inc-001",
    title: "Dashboard outage in EU region",
    description: "EU users are unable to load analytics widgets.",
    severity: "P1",
    state: "open",
    rca_approved: false,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
    bridgeUrl: "",
    attachments: [],
    jiraUrl: "",
    participants: [],
  },
  {
    id: "inc-002",
    title: "API latency spike",
    description: "P95 latency exceeded 2s for the last 10 minutes.",
    severity: "P2",
    state: "mitigating",
    rca_approved: false,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
    bridgeUrl: "",
    attachments: [],
    jiraUrl: "",
    participants: [],
  },
];