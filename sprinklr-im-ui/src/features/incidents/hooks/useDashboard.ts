import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { getIncidents } from "../../../api/endpoints/incidents";
import { Incident, IncidentDetailApi, IncidentListQuery } from "../../../types/incident";
import { DashboardIncident, mapIncidentDetailApiToIncident, toDashboardIncident } from "../mappers/apiToView";
import { displayLabelToStateParam, aggregateStatusCounts } from "../constants/statusMapping";

const SEARCH_DEBOUNCE_MS = 300;

export function useDashboard() {
  const abortRef = useRef<AbortController | null>(null);
  const [apiIncidents, setApiIncidents] = useState<Incident[]>([]);
  const [isLoadingIncidents, setIsLoadingIncidents] = useState(true);
  const [incidentLoadError, setIncidentLoadError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [severityFilter, setSeverityFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [total, setTotal] = useState(0);
  const [statusCounts, setStatusCounts] = useState<Record<string, number>>({});
  const pageSize = 20;

  const fetchIncidents = useCallback(async (pageNum: number, filters?: { searchQuery?: string; severity?: string; status?: string }) => {
    abortRef.current?.abort();
    const controller = new AbortController();
    abortRef.current = controller;

    setIsLoadingIncidents(true);
    setIncidentLoadError(null);

    try {
      const query: IncidentListQuery = {
        page: pageNum,
        page_size: pageSize,
      };

      if (filters?.searchQuery) {
        query.q = filters.searchQuery;
      }
      if (filters?.severity && filters.severity !== "All") {
        query.severity = filters.severity;
      }
      if (filters?.status && filters.status !== "All") {
        // Map display label (e.g. "Investigating") → raw states ("investigating,mitigating")
        const rawStates = displayLabelToStateParam(filters.status);
        if (rawStates) query.state = rawStates;
      }

      const response = await getIncidents(query);
      if (!controller.signal.aborted) {
        setApiIncidents(response.incidents);
        setPage(response.page);
        setTotalPages(response.total_pages);
        setTotal(response.total);
        setStatusCounts(aggregateStatusCounts(response.status_counts ?? {}));
      }
    } catch {
      if (!controller.signal.aborted) {
        setIncidentLoadError("Failed to load incidents");
        setApiIncidents([]);
      }
    } finally {
      if (!controller.signal.aborted) {
        setIsLoadingIncidents(false);
      }
    }
  }, [pageSize]);

  // Debounce search input so we don't fire a request on every keystroke.
  // The abort controller in fetchIncidents cancels any in-flight request
  // when a new one starts, so results always match the latest query.
  useEffect(() => {
    const timer = setTimeout(
      () => fetchIncidents(1, { searchQuery, severity: severityFilter, status: statusFilter }),
      searchQuery ? SEARCH_DEBOUNCE_MS : 0,
    );
    return () => clearTimeout(timer);
  }, [pageSize, searchQuery, severityFilter, statusFilter, fetchIncidents]);

  const goToPage = useCallback((pageNum: number) => {
    fetchIncidents(pageNum, { searchQuery, severity: severityFilter, status: statusFilter });
  }, [fetchIncidents, searchQuery, severityFilter, statusFilter]);

  const incidents: DashboardIncident[] = apiIncidents.map((item) =>
    toDashboardIncident(mapIncidentDetailApiToIncident(item as unknown as IncidentDetailApi))
  );

  const summary = useMemo(() => {
    const active = statusCounts["Active"] ?? 0;
    const pending = statusCounts["Pending"] ?? 0;
    const resolved = statusCounts["Resolved"] ?? 0;
    return { total, active, pending, resolved };
  }, [statusCounts, total]);

  const filteredIncidents = incidents;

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
    page,
    totalPages,
    total,
    pageSize,
    goToPage,
  };
}
