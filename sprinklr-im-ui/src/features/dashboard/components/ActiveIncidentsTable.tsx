import { useNavigate } from "react-router-dom";
import type { DashboardActiveIncident } from "../../../types/dashboard";
import { severityBadgeColor } from "../../incidents/utils/formatters";
import { formatAge, formatRelativeTime, statePillTone } from "../utils/formatters";
import { getServiceLabel, getTeamLabel } from "../../../utils/serviceTeamNormalize";

type ActiveIncidentsTableProps = {
  incidents: DashboardActiveIncident[];
  loading: boolean;
  error: string | null;
};

export default function ActiveIncidentsTable({ incidents, loading, error }: ActiveIncidentsTableProps) {
  const navigate = useNavigate();

  if (loading) {
    return (
      <div className="table-card">
        <table className="table incidents-table">
          <thead>
            <tr>
              <th>Incident</th>
              <th>Title</th>
              <th>Severity</th>
              <th>Team</th>
              <th>Service</th>
              <th>State</th>
              <th>Age</th>
              <th>Last Updated</th>
            </tr>
          </thead>
          <tbody>
            {Array.from({ length: 5 }).map((_, i) => (
              <tr key={i}>
                <td><span className="muted-text skeleton-line" style={{ width: "70px" }} /></td>
                <td><span className="skeleton-line" style={{ width: "180px" }} /></td>
                <td><span className="skeleton-line badge-skeleton" style={{ width: "50px" }} /></td>
                <td><span className="muted-text skeleton-line" style={{ width: "80px" }} /></td>
                <td><span className="muted-text skeleton-line" style={{ width: "90px" }} /></td>
                <td><span className="skeleton-line status-skeleton" style={{ width: "90px" }} /></td>
                <td><span className="muted-text skeleton-line" style={{ width: "50px" }} /></td>
                <td><span className="muted-text skeleton-line" style={{ width: "60px" }} /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  if (incidents.length === 0) {
    return (
      <div className="table-card active-incidents-empty">
        <div className="empty-state-content">
          <span className="empty-state-icon">✓</span>
          <span className="muted-text">Everything looks good right now.</span>
        </div>
      </div>
    );
  }

  return (
    <div className="table-card">
      <table className="table incidents-table">
        <thead>
          <tr>
            <th>Incident</th>
            <th>Title</th>
            <th>Severity</th>
            <th>Team</th>
            <th>Service</th>
            <th>State</th>
            <th>Age</th>
            <th>Last Updated</th>
          </tr>
        </thead>
        <tbody>
          {incidents.map((incident) => (
            <tr
              key={incident.id}
              role="button"
              tabIndex={0}
              onClick={() => navigate(`/incident/${incident.id}`)}
              onKeyDown={(e) => {
                if (e.key === "Enter" || e.key === " ") {
                  e.preventDefault();
                  navigate(`/incident/${incident.id}`);
                }
              }}
            >
              <td className="muted-text incident-id-cell">{incident.display_id}</td>
              <td className="incident-title-cell">
                <strong>{incident.title}</strong>
              </td>
              <td>
                <span className={`badge ${severityBadgeColor(incident.severity)}`}>
                  {incident.severity}
                </span>
              </td>
              <td className="muted-text">{getTeamLabel(incident.team)}</td>
              <td className="muted-text">{getServiceLabel(incident.service)}</td>
              <td>
                <span className="status-pill">
                  <span className={`status-dot ${statePillTone(incident.current_state)}`} />
                  {incident.current_state}
                </span>
              </td>
              <td className="muted-text age-cell">{formatAge(incident.created_at)}</td>
              <td className="muted-text">{formatRelativeTime(incident.updated_at)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
