import { Incident } from "../types/incident";

const now = new Date();
const twoHoursAgo = new Date(now.getTime() - 2 * 60 * 60 * 1000);
const fiveHoursAgo = new Date(now.getTime() - 5 * 60 * 60 * 1000);
const oneHourAgo = new Date(now.getTime() - 1 * 60 * 60 * 1000);
const threeHoursAgo = new Date(now.getTime() - 3 * 60 * 60 * 1000);
const sixHoursAgo = new Date(now.getTime() - 6 * 60 * 60 * 1000);

export const mockIncidents: Incident[] = [
  {
    id: "inc-001",
    title: "Dashboard outage in EU region",
    description: "EU users are unable to load analytics widgets. The service is completely down for customers in EMEA region affecting approximately 50K users.",
    severity: "SEV1",
    state: "open",
    rca_approved: false,
    created_at: twoHoursAgo.toISOString(),
    updated_at: now.toISOString(),
    bridgeUrl: "https://teams.microsoft.com/l/meetup-join/19:meeting_xyz",
    attachments: [
      { id: "att-001", file_name: "dashboard-error-logs.txt", size: 1024, content_type: "text/plain", uploaded_at: twoHoursAgo.toISOString() },
      { id: "att-002", file_name: "eu-metrics.csv", size: 2048, content_type: "text/csv", uploaded_at: twoHoursAgo.toISOString() },
    ],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-001",
    participants: [
      { participant_id: "eng-001", name: "Alice Johnson" },
      { participant_id: "eng-002", name: "Bob Smith" },
    ],
  },
  {
    id: "inc-002",
    title: "API latency spike",
    description: "P95 latency exceeded 2s for the last 10 minutes. Root cause appears to be database connection pool exhaustion.",
    severity: "SEV2",
    state: "mitigating",
    rca_approved: false,
    created_at: fiveHoursAgo.toISOString(),
    updated_at: oneHourAgo.toISOString(),
    bridgeUrl: "https://teams.microsoft.com/l/meetup-join/19:meeting_abc",
    attachments: [
      { id: "att-003", file_name: "api-logs.json", size: 1536, content_type: "application/json", uploaded_at: fiveHoursAgo.toISOString() },
      { id: "att-004", file_name: "database-metrics.png", size: 4096, content_type: "image/png", uploaded_at: fiveHoursAgo.toISOString() },
    ],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-002",
    participants: [
      { participant_id: "sre-001", name: "Charlie Davis" },
      { participant_id: "sre-002", name: "Diana Martinez" },
    ],
  },
  {
    id: "inc-003",
    title: "Authentication service degradation",
    description: "Login failures for 5% of users during peak hours. 2FA service experiencing timeouts.",
    severity: "SEV2",
    state: "mitigating",
    rca_approved: false,
    created_at: threeHoursAgo.toISOString(),
    updated_at: oneHourAgo.toISOString(),
    bridgeUrl: "",
    attachments: [],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-003",
    participants: [
      { participant_id: "sec-001", name: "Eve Wilson" },
    ],
  },
  {
    id: "inc-004",
    title: "Email delivery delay",
    description: "Transactional emails experiencing 30-minute delays. Notification queue backlog detected.",
    severity: "SEV3",
    state: "open",
    rca_approved: false,
    created_at: oneHourAgo.toISOString(),
    updated_at: now.toISOString(),
    bridgeUrl: "",
    attachments: [
      { id: "att-005", file_name: "queue-metrics.json", size: 1024, content_type: "application/json", uploaded_at: oneHourAgo.toISOString() },
    ],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-004",
    participants: [
      { participant_id: "ops-001", name: "Frank Thompson" },
    ],
  },
  {
    id: "inc-005",
    title: "Mobile app crashes on startup",
    description: "iOS app version 4.2.1 crashing on launch. Android version stable. Issue affects ~15K iOS users.",
    severity: "SEV1",
    state: "resolved",
    rca_approved: true,
    created_at: sixHoursAgo.toISOString(),
    updated_at: threeHoursAgo.toISOString(),
    bridgeUrl: "https://teams.microsoft.com/l/meetup-join/19:meeting_mobile",
    attachments: [
      { id: "att-006", file_name: "crash-report.log", size: 2048, content_type: "text/plain", uploaded_at: sixHoursAgo.toISOString() },
      { id: "att-007", file_name: "app-version-info.txt", size: 512, content_type: "text/plain", uploaded_at: sixHoursAgo.toISOString() },
    ],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-005",
    participants: [
      { participant_id: "mob-001", name: "Grace Lee" },
      { participant_id: "mob-002", name: "Henry Chen" },
      { participant_id: "mob-003", name: "Iris Kumar" },
    ],
  },
  {
    id: "inc-006",
    title: "Database replication lag",
    description: "Read replicas lagging 2 minutes behind primary. Analytics dashboard showing stale data.",
    severity: "SEV3",
    state: "resolved",
    rca_approved: true,
    created_at: sixHoursAgo.toISOString(),
    updated_at: threeHoursAgo.toISOString(),
    bridgeUrl: "",
    attachments: [
      { id: "att-008", file_name: "replication-lag-graph.png", size: 3072, content_type: "image/png", uploaded_at: sixHoursAgo.toISOString() },
    ],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-006",
    participants: [
      { participant_id: "dba-001", name: "Jack Morrison" },
    ],
  },
  {
    id: "inc-007",
    title: "CDN edge cache invalidation issue",
    description: "Static assets not updating after deployment. Cache invalidation failed for US-WEST region.",
    severity: "SEV2",
    state: "resolved",
    rca_approved: false,
    created_at: new Date(now.getTime() - 24 * 60 * 60 * 1000).toISOString(),
    updated_at: new Date(now.getTime() - 12 * 60 * 60 * 1000).toISOString(),
    bridgeUrl: "",
    attachments: [
      { id: "att-009", file_name: "cdn-logs.txt", size: 1024, content_type: "text/plain", uploaded_at: new Date(now.getTime() - 24 * 60 * 60 * 1000).toISOString() },
    ],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-007",
    participants: [
      { participant_id: "inf-001", name: "Karen White" },
    ],
  },
  {
    id: "inc-008",
    title: "Rate limiting false positives",
    description: "Legitimate API traffic being blocked by overly aggressive rate limiting rules.",
    severity: "SEV2",
    state: "open",
    rca_approved: false,
    created_at: new Date(now.getTime() - 30 * 60 * 1000).toISOString(),
    updated_at: new Date(now.getTime() - 15 * 60 * 1000).toISOString(),
    bridgeUrl: "",
    attachments: [
      { id: "att-010", file_name: "rate-limit-rules.json", size: 1024, content_type: "application/json", uploaded_at: new Date(now.getTime() - 30 * 60 * 1000).toISOString() },
    ],
    jiraUrl: "https://jira.sprinklr.com/browse/INC-2024-008",
    participants: [
      { participant_id: "sec-002", name: "Liam Patterson" },
    ],
  },
];