import { useNavigate } from "react-router-dom";
import { useDashboard } from "../../features/incidents/hooks/useDashboard";
import { useIncidentWorkflow } from "../../features/incident-detail/hooks/useIncidentWorkflow";
import { buildStateLabelMap } from "../../features/incidents/constants/statusMapping";
import DashboardFilters from "../../features/incidents/components/DashboardFilters";
import IncidentsTable from "../../features/incidents/components/IncidentsTable";
import Pagination from "../../features/incidents/components/Pagination";
import PageLayout from "../../components/layout/PageLayout";

export default function IncidentsList() {
  const navigate = useNavigate();
  const { config: workflowConfig } = useIncidentWorkflow();
  const stateLabels = buildStateLabelMap(workflowConfig.states);
  const {
    isLoadingIncidents,
    incidentLoadError,
    searchQuery,
    setSearchQuery,
    severityFilter,
    setSeverityFilter,
    statusFilter,
    setStatusFilter,
    filteredIncidents,
    page,
    totalPages,
    total,
    pageSize,
    goToPage,
  } = useDashboard();

  return (
    <PageLayout
      breadcrumbs={[
        { label: "Home", href: "/" },
        { label: "Incidents" },
      ]}
      header={{
        title: "All Incidents",
        subtitle: isLoadingIncidents
          ? "Loading incidents..."
          : incidentLoadError ?? `${total} incidents · Click any row to view details`,
      }}
      className="incidents-list"
    >
      <DashboardFilters
        searchQuery={searchQuery}
        onSearchChange={setSearchQuery}
        severityFilter={severityFilter}
        onSeverityChange={setSeverityFilter}
        statusFilter={statusFilter}
        onStatusChange={setStatusFilter}
      />

      <div className="surface-card incidents-table-card">
        <IncidentsTable
          isLoading={isLoadingIncidents}
          error={incidentLoadError}
          incidents={filteredIncidents}
          stateLabels={stateLabels}
          onSelectIncident={(id) => navigate(`/incident/${id}`)}
        />

        {!isLoadingIncidents && (
          <Pagination
            page={page}
            totalPages={totalPages}
            total={total}
            pageSize={pageSize}
            onPageChange={goToPage}
          />
        )}
      </div>
    </PageLayout>
  );
}
