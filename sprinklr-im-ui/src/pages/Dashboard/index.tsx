import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import PageLayout from "../../components/layout/PageLayout";
import { useDashboardData } from "../../features/dashboard/hooks/useDashboardData";
import OverviewCards from "../../features/dashboard/components/OverviewCards";
import WorkflowMetrics from "../../features/dashboard/components/WorkflowMetrics";
import DashboardLineChart from "../../features/dashboard/components/DashboardLineChart";
import IncidentsTable from "../../features/incidents/components/IncidentsTable";
import Pagination from "../../features/incidents/components/Pagination";
import { activeIncidentToDashboardIncident } from "../../features/incidents/mappers/apiToView";
import { rankedIncidentSearch } from "../../features/incidents/utils/search";
import { buildStateLabelMap } from "../../features/incidents/constants/statusMapping";
import { useFormOptions } from "../../features/incident-form/hooks/useFormOptions";
import { useIncidentWorkflow } from "../../features/incident-detail/hooks/useIncidentWorkflow";

const PAGE_SIZE = 20;

export default function Dashboard() {
  const navigate = useNavigate();
  const { data, loading, error } = useDashboardData();
  const { severityOptions } = useFormOptions();
  const { config: workflowConfig } = useIncidentWorkflow();
  const stateLabels = buildStateLabelMap(workflowConfig.states);

  const [search, setSearch] = useState("");
  const [severityFilter, setSeverityFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");
  // Default: ascending order of age (youngest age first = most recently created).
  const [ageOrder, setAgeOrder] = useState<"asc" | "desc">("asc");
  const [page, setPage] = useState(1);

  const allIncidents = useMemo(
    () => (data?.active_incidents ?? []).map(activeIncidentToDashboardIncident),
    [data]
  );

  // Apply severity + status filters, then rank by search relevance (title-priority).
  // When there is no search term, fall back to age ordering.
  const matchedIncidents = useMemo(() => {
    const filtered = allIncidents.filter((inc) => {
      if (severityFilter !== "All" && inc.severity !== severityFilter) return false;
      if (statusFilter !== "All" && inc.currentState !== statusFilter) return false;
      return true;
    });

    if (search.trim()) {
      // Ranked search already orders strongest title matches first.
      return rankedIncidentSearch(filtered, search);
    }

    return [...filtered].sort((a, b) => {
      const aTime = new Date(a.createdAt).getTime();
      const bTime = new Date(b.createdAt).getTime();
      return ageOrder === "asc" ? bTime - aTime : aTime - bTime;
    });
  }, [allIncidents, search, severityFilter, statusFilter, ageOrder]);

  // Reset to first page whenever the result set changes shape.
  useEffect(() => {
    setPage(1);
  }, [search, severityFilter, statusFilter, ageOrder]);

  const totalPages = Math.max(1, Math.ceil(matchedIncidents.length / PAGE_SIZE));
  const currentPage = Math.min(page, totalPages);
  const visibleIncidents = matchedIncidents.slice(
    (currentPage - 1) * PAGE_SIZE,
    currentPage * PAGE_SIZE
  );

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
            <div className="muted-text">Mean time to x</div>
          </div>
        </div>
        <WorkflowMetrics metrics={data?.workflow_metrics ?? []} loading={loading} />
      </section>

      <section className="dashboard-section">
        <div className="dashboard-trend-grid">
          <DashboardLineChart
            title="Incident Volume"
            subtitle="Incidents created over the last 6 months"
            data={data?.trends?.incident_volume}
            loading={loading}
          />
          <DashboardLineChart
            title="Customers Impacted"
            subtitle="Distinct customers affected over the last 6 months"
            data={data?.trends?.customers_impacted}
            loading={loading}
          />
        </div>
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
                  : `${matchedIncidents.length} of ${allIncidents.length} incidents · Click any row to view details`}
            </div>
          </div>
        </div>

        <div className="dashboard-incident-filters">
          <input
            className="dashboard-search-input"
            type="search"
            placeholder="Search incidents (title, id, team, service)…"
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

        <IncidentsTable
          isLoading={loading}
          error={error}
          incidents={visibleIncidents}
          stateLabels={stateLabels}
          onSelectIncident={(id) => navigate(`/incident/${id}`)}
        />

        {!loading && (
          <Pagination
            page={currentPage}
            totalPages={totalPages}
            total={matchedIncidents.length}
            pageSize={PAGE_SIZE}
            onPageChange={setPage}
          />
        )}
      </section>
    </PageLayout>
  );
}
