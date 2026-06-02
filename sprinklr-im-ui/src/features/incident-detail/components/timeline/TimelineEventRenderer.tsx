import { TimelineEntry } from "../../../../types/timeline";

type TimelineEventRendererProps = {
  entry: TimelineEntry;
};

function formatTimestamp(dateStr: string): string {
  const d = new Date(dateStr);
  const time = d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  const date = d.toLocaleDateString([], { month: "short", day: "numeric" });
  return `${date} ${time}`;
}

function deriveTitle(entry: TimelineEntry): string {
  if (entry.title) return entry.title;

  const type = entry.entry_type.toLowerCase();
  const typeLabels: Record<string, string> = {
    created: "Incident Created",
    create: "Incident Created",
    status_change: "Status Changed",
    state_change: "Status Changed",
    severity_change: "Severity Changed",
    assignment: "Assignment Updated",
    bridge_added: "Bridge Added",
    bridge_ended: "Bridge Ended",
    bridge_update: "Bridge Updated",
    jira_link: "Jira Linked",
    jira_updated: "Jira Updated",
    rca_action: "RCA Action",
    participant_added: "Participant Added",
    timing_recorded: "Timing Recorded",
    extended_details_updated: "Details Updated",
    responder_update: "Responder Update",
    note: "Operational Note",
    update: "Operational Note",
  };

  return typeLabels[type] ?? "Event";
}

export default function TimelineEventRenderer({ entry }: TimelineEventRendererProps) {
  const title = deriveTitle(entry);
  const description = entry.content;
  const timestamp = formatTimestamp(entry.created_at);

  return (
    <li className="timeline-event">
      <div className="timeline-event-body">
        <div className="timeline-event-meta">
          <span className="timeline-event-time">{timestamp}</span>
        </div>
        <div className="timeline-event-title">{title}</div>
        <p className="timeline-event-content">{description}</p>
      </div>
    </li>
  );
}
