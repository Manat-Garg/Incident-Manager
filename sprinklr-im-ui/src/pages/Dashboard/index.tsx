import PageLayout from "../../components/layout/PageLayout";
import { useDashboardData } from "../../features/dashboard/hooks/useDashboardData";
import OverviewCards from "../../features/dashboard/components/OverviewCards";
import WorkflowMetrics from "../../features/dashboard/components/WorkflowMetrics";
import ActiveIncidentsTable from "../../features/dashboard/components/ActiveIncidentsTable";

export default function Dashboard() {
  const { data, loading, error, refetch } = useDashboardData();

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
                  : `${data?.active_incidents.length ?? 0} active incidents · Click any row to view details`}
            </div>
          </div>
        </div>
        <ActiveIncidentsTable
          incidents={data?.active_incidents ?? []}
          loading={loading}
          error={error}
        />
      </section>
    </PageLayout>
  );
}
