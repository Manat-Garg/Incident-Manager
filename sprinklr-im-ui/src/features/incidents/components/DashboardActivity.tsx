import { DashboardIncident } from "../mappers/apiToView";
import { severityBadgeColor } from "../utils/formatters";
import StatusPill from "./StatusPill";

type DashboardActivityProps = {
  incidents: DashboardIncident[];
};

export default function DashboardActivity({ incidents }: DashboardActivityProps) {
  if (incidents.length === 0) {
    return <div className="muted-text section-empty-state">No recent activity.</div>;
  }

  return (
    <ul className="dashboard-activity-list">
      {incidents.map((incident) => (
        <li key={incident.id} className="dashboard-activity-item">
          <div className="dashboard-activity-header">
            <span className={`badge ${severityBadgeColor(incident.severity)}`}>{incident.severity}</span>
            <StatusPill status={incident.status} />
          </div>
          <div className="dashboard-activity-title">{incident.title}</div>
          <div className="dashboard-activity-meta muted-text">
            {incident.displayId} · {incident.service} · {incident.startedAt}
          </div>
        </li>
      ))}
    </ul>
  );
}
