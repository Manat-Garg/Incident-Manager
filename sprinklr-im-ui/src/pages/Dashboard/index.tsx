import { useNavigate } from "react-router-dom";
import { useDashboard } from "../../features/incidents/hooks/useDashboard";
import DashboardHealthMetrics from "../../features/incidents/components/DashboardHealthMetrics";
import DashboardFilters from "../../features/incidents/components/DashboardFilters";
import IncidentOverviewCards from "../../features/incidents/components/IncidentOverviewCards";
import DashboardActivity from "../../features/incidents/components/DashboardActivity";
import Breadcrumbs from "../../components/navigation/Breadcrumbs";

export default function Dashboard() {
  const navigate = useNavigate();
  const {
    isLoadingIncidents,
    incidentLoadError,
    searchQuery,
    setSearchQuery,
    severityFilter,
    setSeverityFilter,
    statusFilter,
    setStatusFilter,
    summary,
    incidents,
    filteredIncidents,
  } = useDashboard();

  const severityOrder: Record<string, number> = { SEV1: 1, SEV2: 2, SEV3: 3, SEV4: 4 };
  const sortedIncidents = [...filteredIncidents].sort(
    (a, b) => (severityOrder[a.severity] || 5) - (severityOrder[b.severity] || 5)
  );

  const recentIncidents = sortedIncidents.slice(0, 5);

  return (
    <div className="page-content dashboard command-center">
      <Breadcrumbs items={[{ label: "Home" }]} />
      <header className="dashboard-header">
        <div>
          <h1>Dashboard</h1>
          <p>Operational overview · Real-time incident health</p>
        </div>
        {/* TODO : wire to API */}
        <span className="dashboard-refresh">
          Last updated{" "}
          {new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
        </span>
      </header>

      <DashboardHealthMetrics summary={summary} incidents={incidents} />

      <DashboardFilters
        searchQuery={searchQuery}
        onSearchChange={setSearchQuery}
        severityFilter={severityFilter}
        onSeverityChange={setSeverityFilter}
        statusFilter={statusFilter}
        onStatusChange={setStatusFilter}
      />

      <div className="dashboard-main">
        <section className="dashboard-overview">
          <div className="section-header">
            <div>
              <h3>Ongoing Incidents</h3>
              <div className="muted-text">
                {isLoadingIncidents
                  ? "Loading incidents..."
                  : incidentLoadError ?? `${filteredIncidents.length} incidents · Click any card to view details`}
              </div>
            </div>
          </div>

          <IncidentOverviewCards
            isLoading={isLoadingIncidents}
            error={incidentLoadError}
            incidents={sortedIncidents}
            onSelectIncident={(id) => navigate(`/incident/${id}`)}
          />
        </section>

        <aside className="dashboard-activity-panel">
          <div className="section-header">
            <h3>Recent Activity</h3>
          </div>
          <DashboardActivity incidents={recentIncidents} />
        </aside>
      </div>
    </div>
  );
}
