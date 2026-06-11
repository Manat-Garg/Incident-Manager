import { Incident } from "../../../../types/incident";
import { Bridge } from "../../../../types/bridge";

type IncidentQuickActionsProps = {
  incident: Incident | null;
  bridges: Bridge[];
  onJoinBridge?: (bridge: Bridge) => void;
  jiraTicketUrl?: string;
  jiraTicketId?: string;
};

export default function IncidentQuickActions({
  incident,
  bridges,
  onJoinBridge,
  jiraTicketUrl,
  jiraTicketId,
}: IncidentQuickActionsProps) {
  const activeBridges = bridges.filter((b) => b.active);
  const hasJira = Boolean(jiraTicketUrl || jiraTicketId);
  const hasBridges = activeBridges.length > 0;

  if (!hasJira && !hasBridges) return null;

  return (
    <div className="incident-quick-actions">
      {hasJira && (
        <a
          className="quick-action-link"
          href={jiraTicketUrl || "#"}
          target="_blank"
          rel="noopener noreferrer"
        >
          <span className="quick-action-icon">J</span>
          <span className="quick-action-label">Jira Ticket</span>
          <span className="quick-action-value">{jiraTicketId || "View Ticket"}</span>
        </a>
      )}
      {hasBridges && activeBridges.map((bridge) => (
        <div key={bridge.id} className="quick-action-bridge">
          <span className="quick-action-icon">B</span>
          <span className="quick-action-label">Bridge</span>
          <span className="quick-action-value">{bridge.title}</span>
          {onJoinBridge && (
            <button
              className="quick-action-join"
              type="button"
              onClick={() => onJoinBridge(bridge)}
            >
              Join
            </button>
          )}
        </div>
      ))}
    </div>
  );
}
