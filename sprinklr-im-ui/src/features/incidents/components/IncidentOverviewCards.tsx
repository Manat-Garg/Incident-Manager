import { DashboardIncident } from "../mappers/apiToView";
import { severityBadgeColor } from "../utils/formatters";
import StatusPill from "./StatusPill";

type IncidentOverviewCardsProps = {
  isLoading: boolean;
  error: string | null;
  incidents: DashboardIncident[];
  onSelectIncident: (incidentId: string) => void;
};

export default function IncidentOverviewCards({
  isLoading,
  error,
  incidents,
  onSelectIncident,
}: IncidentOverviewCardsProps) {
  if (isLoading) {
    return <div className="dashboard-cards-loading muted-text">Loading incidents...</div>;
  }

  if (incidents.length === 0) {
    return <div className="dashboard-cards-empty muted-text">{error ?? "No incidents found."}</div>;
  }

  return (
    <div className="dashboard-cards">
      {incidents.map((incident) => (
        <div
          key={incident.id}
          className="incident-card"
          role="button"
          tabIndex={0}
          onClick={() => onSelectIncident(incident.id)}
          onKeyDown={(event) => {
            if (event.key === "Enter" || event.key === " ") {
              event.preventDefault();
              onSelectIncident(incident.id);
            }
          }}
        >
          <div className="incident-card-header">
            <span className="muted-text incident-card-id">{incident.displayId}</span>
            <span className={`badge ${severityBadgeColor(incident.severity)}`}>{incident.severity}</span>
            <StatusPill status={incident.status} />
          </div>
          <div className="incident-card-title">{incident.title}</div>
          <div className="incident-card-meta">
            <span className="muted-text">{incident.service}</span>
            <span className="muted-text">·</span>
            <span className="muted-text">{incident.team}</span>
            <span className="muted-text">·</span>
            <span className="muted-text">{incident.startedAt}</span>
          </div>
          <div className="incident-card-footer">
            <span className={`info-pill ${incident.info.toLowerCase()}`}>{incident.info}</span>
          </div>
        </div>
      ))}
    </div>
  );
}
