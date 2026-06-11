import type { DashboardOverview } from "../../../types/dashboard";

type OverviewCardsProps = {
  overview: DashboardOverview;
  loading: boolean;
};

export default function OverviewCards({ overview, loading }: OverviewCardsProps) {
  const cards = [
    { label: "Active Incidents", value: overview.active_incidents },
    { label: "Critical Incidents", value: overview.critical_incidents },
    { label: "Created Today", value: overview.created_today },
    { label: "Resolved Today", value: overview.resolved_today },
  ];

  if (loading) {
    return (
      <div className="dashboard-kpi-grid">
        {cards.map((_, i) => (
          <div key={i} className="metric-card kpi-skeleton">
            <span className="metric-label skeleton-line" style={{ width: "60%" }} />
            <span className="metric-value skeleton-line" style={{ width: "40%" }} />
          </div>
        ))}
      </div>
    );
  }

  return (
    <div className="dashboard-kpi-grid">
      {cards.map((card) => (
        <div key={card.label} className="metric-card kpi-card">
          <span className="metric-label">{card.label}</span>
          <span className="metric-value kpi-value">{card.value}</span>
        </div>
      ))}
    </div>
  );
}
