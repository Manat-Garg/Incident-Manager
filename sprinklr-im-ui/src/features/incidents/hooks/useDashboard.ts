import { useEffect, useMemo, useState } from "react";
import { getIncidents } from "../../../api/endpoints/incidents";
import { Incident, IncidentDetailApi } from "../../../types/incident";
import { DashboardIncident, mapIncidentDetailApiToIncident, toDashboardIncident } from "../mappers/apiToView";

export function useDashboard() {
  const [apiIncidents, setApiIncidents] = useState<Incident[]>([]);
  const [isLoadingIncidents, setIsLoadingIncidents] = useState(true);
  const [incidentLoadError, setIncidentLoadError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [severityFilter, setSeverityFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");

  useEffect(() => {
    let isMounted = true;

    async function fetchIncidents() {
      setIsLoadingIncidents(true);
      setIncidentLoadError(null);

      try {
        const nextIncidents = await getIncidents();
        if (isMounted) {
          setApiIncidents(nextIncidents);
        }
      } catch {
        if (isMounted) {
          setIncidentLoadError("Failed to load incidents");
          setApiIncidents([]);
        }
      } finally {
        if (isMounted) {
          setIsLoadingIncidents(false);
        }
      }
    }

    fetchIncidents();

    return () => {
      isMounted = false;
    };
  }, []);

  const incidents: DashboardIncident[] = apiIncidents.map((item) =>
    toDashboardIncident(mapIncidentDetailApiToIncident(item as unknown as IncidentDetailApi))
  );

  const summary = useMemo(() => {
    const total = incidents.length;
    const active = incidents.filter((item) => item.status === "Active").length;
    const pending = incidents.filter((item) => item.status === "Pending").length;
    const resolved = incidents.filter((item) => item.status === "Resolved").length;
    return { total, active, pending, resolved };
  }, [incidents]);

  const filteredIncidents = useMemo(() => {
    return incidents.filter((incident) => {
      const query = searchQuery.trim().toLowerCase();
      const matchesQuery =
        !query ||
        incident.displayId.toLowerCase().includes(query) ||
        incident.title.toLowerCase().includes(query) ||
        incident.service.toLowerCase().includes(query) ||
        incident.team.toLowerCase().includes(query);
      const matchesSeverity = severityFilter === "All" || incident.severity === severityFilter;
      const matchesStatus = statusFilter === "All" || incident.status === statusFilter;
      return matchesQuery && matchesSeverity && matchesStatus;
    });
  }, [incidents, searchQuery, severityFilter, statusFilter]);

  return {
    incidents,
    isLoadingIncidents,
    incidentLoadError,
    searchQuery,
    setSearchQuery,
    severityFilter,
    setSeverityFilter,
    statusFilter,
    setStatusFilter,
    summary,
    filteredIncidents,
  };
}
