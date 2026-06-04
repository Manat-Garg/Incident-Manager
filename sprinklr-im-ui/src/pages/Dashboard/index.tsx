import { useNavigate } from "react-router-dom";
import { useDashboard } from "../../features/incidents/hooks/useDashboard";
import DashboardHealthMetrics from "../../features/incidents/components/DashboardHealthMetrics";
import DashboardFilters from "../../features/incidents/components/DashboardFilters";
import IncidentOverviewCards from "../../features/incidents/components/IncidentOverviewCards";
import DashboardActivity from "../../features/incidents/components/DashboardActivity";
import PageLayout from "../../components/layout/PageLayout";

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
    <PageLayout
      breadcrumbs={[{ label: "Home", href: "/" }, { label: "Dashboard" }]}
      header={{
        title: "Dashboard",
        subtitle: "Operational overview · Real-time incident health",
      }}
      className="dashboard command-center"
    >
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
              <h2>Ongoing Incidents</h2>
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
            <h2>Recent Activity</h2>
          </div>
          <DashboardActivity incidents={recentIncidents} />
        </aside>
      </div>
    </PageLayout>
  );
}
