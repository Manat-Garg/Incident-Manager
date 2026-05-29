import { DashboardIncident } from "../mappers/apiToView";
import { severityBadgeColor } from "../utils/formatters";
import StatusPill from "./StatusPill";

type IncidentsTableProps = {
  isLoading: boolean;
  error: string | null;
  incidents: DashboardIncident[];
  onSelectIncident: (incidentId: string) => void;
};

export default function IncidentsTable({ isLoading, error, incidents, onSelectIncident }: IncidentsTableProps) {
  return (
    <div className="table-card">
      <table className="table incidents-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>Title</th>
            <th>Severity</th>
            <th>Status</th>
            <th>Service</th>
            <th>Team</th>
            <th>Started At</th>
            <th>Affected Users</th>
            <th>Info</th>
          </tr>
        </thead>
        <tbody>
          {isLoading && (
            <tr>
              <td className="muted-text" colSpan={9}>
                Loading incidents...
              </td>
            </tr>
          )}
          {!isLoading && incidents.length === 0 && (
            <tr>
              <td className="muted-text" colSpan={9}>
                {error ?? "No incidents found."}
              </td>
            </tr>
          )}
          {!isLoading &&
            incidents.map((incident) => (
              <tr
                key={incident.id}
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
                <td className="muted-text">{incident.displayId}</td>
                <td>
                  <strong>{incident.title}</strong>
                </td>
                <td>
                  <span className={`badge ${severityBadgeColor(incident.severity)}`}>
                    {incident.severity}
                  </span>
                </td>
                <td>
                  <StatusPill status={incident.status} />
                </td>
                <td className="muted-text">{incident.service}</td>
                <td className="muted-text">{incident.team}</td>
                <td className="muted-text">{incident.startedAt}</td>
                <td>{incident.affectedUsers || "-"}</td>
                <td>
                  <span className={`info-pill ${incident.info.toLowerCase()}`}>{incident.info}</span>
                </td>
              </tr>
            ))}
        </tbody>
      </table>
    </div>
  );
}
