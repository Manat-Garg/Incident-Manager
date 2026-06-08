import { useNavigate } from "react-router-dom";
import { useDashboard } from "../../features/incidents/hooks/useDashboard";
import DashboardFilters from "../../features/incidents/components/DashboardFilters";
import IncidentsTable from "../../features/incidents/components/IncidentsTable";
import PageLayout from "../../components/layout/PageLayout";

export default function IncidentsList() {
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
    filteredIncidents,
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
          : incidentLoadError ?? `${filteredIncidents.length} incidents · Click any row to view details`,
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
          onSelectIncident={(id) => navigate(`/incident/${id}`)}
        />
      </div>
    </PageLayout>
  );
}
