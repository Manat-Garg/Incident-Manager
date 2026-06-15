import { useMemo, useState } from "react";
import PageLayout from "../../components/layout/PageLayout";
import { useDashboardData } from "../../features/dashboard/hooks/useDashboardData";
import OverviewCards from "../../features/dashboard/components/OverviewCards";
import WorkflowMetrics from "../../features/dashboard/components/WorkflowMetrics";
import ActiveIncidentsTable from "../../features/dashboard/components/ActiveIncidentsTable";
import { useFormOptions } from "../../features/incident-form/hooks/useFormOptions";
import { useIncidentWorkflow } from "../../features/incident-detail/hooks/useIncidentWorkflow";

export default function Dashboard() {
  const { data, loading, error } = useDashboardData();
  const { severityOptions } = useFormOptions();
  const { config: workflowConfig } = useIncidentWorkflow();

  const [search, setSearch] = useState("");
  const [severityFilter, setSeverityFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");
  // Default: ascending order of age (youngest age first = most recently created).
  const [ageOrder, setAgeOrder] = useState<"asc" | "desc">("asc");

  const allIncidents = useMemo(() => data?.active_incidents ?? [], [data]);

  const visibleIncidents = useMemo(() => {
    const term = search.trim().toLowerCase();

    const filtered = allIncidents.filter((inc) => {
      if (severityFilter !== "All" && inc.severity !== severityFilter) return false;
      if (statusFilter !== "All" && inc.current_state !== statusFilter) return false;
      if (term) {
        const haystack = `${inc.display_id} ${inc.title} ${inc.team} ${inc.service}`.toLowerCase();
        if (!haystack.includes(term)) return false;
      }
      return true;
    });

    // Sort by age. age = now - created_at. Ascending age = newest created first.
    return [...filtered].sort((a, b) => {
      const aTime = new Date(a.created_at).getTime();
      const bTime = new Date(b.created_at).getTime();
      return ageOrder === "asc" ? bTime - aTime : aTime - bTime;
    });
  }, [allIncidents, search, severityFilter, statusFilter, ageOrder]);

  return (
    <PageLayout
      breadcrumbs={[{ label: "Home", href: "/" }, { label: "Dashboard" }]}
      header={{
        title: "Dashboard",
        subtitle: "Operational overview · Real-time incident health",
      }}
      className="dashboard-v1"
    >
      <section className="dashboard-section">
        <div className="section-header">
          <div>
            <h2>Incident Overview</h2>
          </div>
        </div>
        <OverviewCards overview={data?.overview ?? { active_incidents: 0, critical_incidents: 0, created_today: 0, resolved_today: 0 }} loading={loading} />
      </section>

      <section className="dashboard-section">
        <div className="section-header">
          <div>
            <h2>Workflow Metrics</h2>
            <div className="muted-text">Mean time to x · Computed from workflow state transitions</div>
          </div>
        </div>
        <WorkflowMetrics metrics={data?.workflow_metrics ?? []} loading={loading} />
      </section>

      <section className="dashboard-section">
        <div className="section-header">
          <div>
            <h2>Active Incidents</h2>
            <div className="muted-text">
              {loading
                ? "Loading incidents..."
                : error
                  ? error
                  : `${visibleIncidents.length} of ${allIncidents.length} incidents · Click any row to view details`}
            </div>
          </div>
        </div>

        <div className="dashboard-incident-filters">
          <input
            className="dashboard-search-input"
            type="search"
            placeholder="Search incidents (id, title, team, service)…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <select
            className="dashboard-filter-select"
            value={severityFilter}
            onChange={(e) => setSeverityFilter(e.target.value)}
            aria-label="Filter by severity"
          >
            <option value="All">All Severity</option>
            {severityOptions.map((opt) => (
              <option key={opt.key} value={opt.key}>{opt.label}</option>
            ))}
          </select>
          <select
            className="dashboard-filter-select"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            aria-label="Filter by status"
          >
            <option value="All">All Status</option>
            {workflowConfig.states.map((state) => (
              <option key={state.name} value={state.name}>{state.label}</option>
            ))}
          </select>
          <select
            className="dashboard-filter-select"
            value={ageOrder}
            onChange={(e) => setAgeOrder(e.target.value as "asc" | "desc")}
            aria-label="Sort by age"
          >
            <option value="asc">Age ↑ (newest first)</option>
            <option value="desc">Age ↓ (oldest first)</option>
          </select>
        </div>

        <ActiveIncidentsTable
          incidents={visibleIncidents}
          loading={loading}
          error={error}
        />
      </section>
    </PageLayout>
  );
}
