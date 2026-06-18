import { DashboardIncident } from "../mappers/apiToView";
import { severityBadgeColor } from "../utils/formatters";
import { stateLabel } from "../constants/statusMapping";
import { formatAge, formatRelativeTime, statePillTone } from "../../dashboard/utils/formatters";

type IncidentsTableProps = {
  isLoading: boolean;
  error: string | null;
  incidents: DashboardIncident[];
  /** raw workflow state → human label, from the workflow config */
  stateLabels: Record<string, string>;
  onSelectIncident: (incidentId: string) => void;
};

const COLUMNS = ["ID", "Title", "Severity", "Status", "Service", "Team", "Age", "Last Updated"];

export default function IncidentsTable({
  isLoading,
  error,
  incidents,
  stateLabels,
  onSelectIncident,
}: IncidentsTableProps) {
  return (
    <div className="table-card">
      <table className="table incidents-table">
        <thead>
          <tr>
            {COLUMNS.map((col) => (
              <th key={col}>{col}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {isLoading && (
            <tr>
              <td className="muted-text" colSpan={COLUMNS.length}>
                Loading incidents...
              </td>
            </tr>
          )}
          {!isLoading && incidents.length === 0 && (
            <tr>
              <td className="muted-text" colSpan={COLUMNS.length}>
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
                  <span className="status-pill">
                    <span className={`status-dot ${statePillTone(incident.currentState)}`} />
                    {stateLabel(incident.currentState, stateLabels)}
                  </span>
                </td>
                <td className="muted-text">{incident.service}</td>
                <td className="muted-text">{incident.team}</td>
                <td className="muted-text">{incident.createdAt ? formatAge(incident.createdAt) : "—"}</td>
                <td className="muted-text">{incident.updatedAt ? formatRelativeTime(incident.updatedAt) : "—"}</td>
              </tr>
            ))}
        </tbody>
      </table>
    </div>
  );
}
