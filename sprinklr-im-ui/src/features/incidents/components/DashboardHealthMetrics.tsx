import { DashboardIncident } from "../mappers/apiToView";

type DashboardHealthMetricsProps = {
  summary: {
    total: number;
    active: number;
    pending: number;
    resolved: number;
  };
  incidents: DashboardIncident[];
};

export default function DashboardHealthMetrics({ summary, incidents }: DashboardHealthMetricsProps) {
  const critical = incidents.filter((i) => i.severity === "SEV1").length;
  const slaRisk = incidents.filter(
    (i) => i.status === "Active" && (i.severity === "SEV1" || i.severity === "SEV2")
  ).length;
  const open = summary.active + summary.pending;
  const resolved = summary.resolved;

  return (
    <div className="dashboard-metrics-grid">
      <div className="metric-card">
        <span className="metric-label">Active Incidents</span>
        <span className="metric-value">{summary.active}</span>
      </div>
      <div className="metric-card">
        <span className="metric-label">Critical Incidents</span>
        <span className="metric-value">{critical}</span>
      </div>
      <div className="metric-card">
        <span className="metric-label">SLA Risk</span>
        <span className="metric-value">{slaRisk}</span>
      </div>
      <div className="metric-card">
        <span className="metric-label">MTTR</span>
        <span className="metric-value">-</span>
      </div>
      <div className="metric-card">
        <span className="metric-label">Open vs Resolved</span>
        <div className="metric-comparison">
          <span className="metric-open">{open}</span>
          <span className="metric-divider">/</span>
          <span className="metric-resolved">{resolved}</span>
        </div>
      </div>
    </div>
  );
}
