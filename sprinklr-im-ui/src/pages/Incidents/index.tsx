import { useNavigate } from "react-router-dom";
import { useDashboard } from "../../features/incidents/hooks/useDashboard";
import DashboardFilters from "../../features/incidents/components/DashboardFilters";
import IncidentsTable from "../../features/incidents/components/IncidentsTable";
import Breadcrumbs from "../../components/navigation/Breadcrumbs";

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
    <div className="page-content incidents-list">
      <Breadcrumbs
        items={[
          { label: "Home", href: "/" },
          { label: "Incidents" },
        ]}
      />
      <header className="incidents-list-header">
        <div>
          <h1>All Incidents</h1>
          <p className="muted-text">
            {isLoadingIncidents
              ? "Loading incidents..."
              : incidentLoadError ?? `${filteredIncidents.length} incidents · Click any row to view details`}
          </p>
        </div>
      </header>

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
    </div>
  );
}
