import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { getCustomers, getCustomerIncidentHistory } from "../../../api/endpoints/customers";
import { Customer } from "../../../types/customer";
import { CustomerIncident } from "../../../types/incident";
import { formatStartedAt } from "../../../utils/dates";
import { useIncidentWorkflow } from "../../../features/incident-detail/hooks/useIncidentWorkflow";
import {
  extractLifecycleTimestamps,
  computeLifecycleMetrics,
} from "../../../features/incident-detail/utils/lifecycle/calculations";

// ── Status helpers ────────────────────────────────────────────────────────────

function normalizeStatus(state: string): string {
  const s = (state ?? "").toLowerCase().replace(/[\s_-]+/g, "");
  if (s === "open" || s === "active") return "Active";
  if (s === "investigating" || s === "mitigating" || s === "inprogress") return "Investigating";
  if (s === "resolved" || s === "closed") return "Resolved";
  return "Pending";
}

function isActive(state: string): boolean {
  // Active = anything that hasn't reached the terminal "closed" state.
  return (state ?? "").toLowerCase().trim() !== "closed";
}

// ── Duration helpers ──────────────────────────────────────────────────────────

function minutesBetween(from: string, to: string): number {
  const a = new Date(from).getTime();
  const b = new Date(to).getTime();
  if (Number.isNaN(a) || Number.isNaN(b) || b <= a) return 0;
  return Math.round((b - a) / 60000);
}

function formatMinutes(mins: number): string {
  if (mins <= 0) return "—";
  if (mins < 60) return `${mins}m`;
  const h = Math.floor(mins / 60);
  const m = mins % 60;
  return m === 0 ? `${h}h` : `${h}h ${m}m`;
}

function formatDuration(createdAt: string, updatedAt: string, state: string): string {
  const resolved = normalizeStatus(state) === "Resolved";
  const end = resolved ? updatedAt : new Date().toISOString();
  const mins = minutesBetween(createdAt, end);
  return formatMinutes(mins);
}

// ── Metric aggregation helpers ─────────────────────────────────────────────────
// Trends are derived entirely from each incident's real per-state timing records,
// interpreted through the workflow config (same machinery the incident lifecycle
// panel uses). Nothing is synthesised: metric names, ordering, and stage durations
// all come from WorkflowConfig + StateTimingRecord[].

type MetricSample = { createdAt: string; value: number };

function mean(values: number[]): number {
  return values.length ? Math.round(values.reduce((s, v) => s + v, 0) / values.length) : 0;
}

/**
 * Real period-over-period change: mean of the last 6 weeks vs the prior 6 weeks.
 * Returns "" when either window lacks data (no invented deltas). Lower = better,
 * so a negative percentage represents an improvement.
 */
function periodDelta(samples: MetricSample[]): string {
  const now = Date.now();
  const HALF_MS = 6 * 7 * 24 * 3600 * 1000;
  const recent: number[] = [];
  const prior: number[] = [];
  for (const s of samples) {
    const age = now - new Date(s.createdAt).getTime();
    if (age <= HALF_MS) recent.push(s.value);
    else if (age <= 2 * HALF_MS) prior.push(s.value);
  }
  if (recent.length === 0 || prior.length === 0) return "";
  const r = mean(recent);
  const p = mean(prior);
  if (p === 0) return "";
  const pct = Math.round(((r - p) / p) * 100);
  return pct === 0 ? "0%" : pct < 0 ? `${pct}%` : `+${pct}%`;
}

// ── Trend sparkline generator ─────────────────────────────────────────────────
// Buckets real per-incident samples into 12 weekly averages. Empty weeks are
// interpolated from neighbouring real values for a continuous line (interpolation
// of measured data, not fabrication of metric values).

function buildSparklinePoints(
  samples: MetricSample[],
  weeks = 12,
): { week: number; value: number; label: string }[] {
  const now = Date.now();
  const bucket: number[][] = Array.from({ length: weeks }, () => []);

  for (const s of samples) {
    const age = (now - new Date(s.createdAt).getTime()) / (7 * 24 * 3600 * 1000);
    const idx = Math.floor(age);
    if (idx >= 0 && idx < weeks && s.value > 0) {
      bucket[weeks - 1 - idx].push(s.value);
    }
  }

  // Per-bucket average, then forward/backward fill empty weeks from real neighbours
  const raw: (number | null)[] = bucket.map((b) =>
    b.length === 0 ? null : b.reduce((s, x) => s + x, 0) / b.length
  );
  for (let i = 0; i < raw.length; i++) {
    if (raw[i] === null) {
      const prev = raw.slice(0, i).reverse().find((v) => v !== null) ?? null;
      const next = raw.slice(i + 1).find((v) => v !== null) ?? null;
      raw[i] = prev !== null && next !== null ? (prev + next) / 2 : (prev ?? next ?? 0);
    }
  }

  const weekLabels = Array.from({ length: weeks }, (_, i) => {
    const d = new Date(now - (weeks - 1 - i) * 7 * 24 * 3600 * 1000);
    return d.toLocaleDateString("en-US", { month: "short", day: "numeric" });
  });

  return (raw as number[]).map((value, week) => ({ week, value, label: weekLabels[week] }));
}

// Tone palette assigned to metric cards in workflow order.
const METRIC_TONES = ["blue", "purple", "orange", "green", "teal", "red"];

// ── Public types ──────────────────────────────────────────────────────────────

export type CustomerDetailIncident = {
  id: string;
  displayId: string;
  title: string;
  severity: string;
  status: string;
  state: string;
  service: string;
  startedAt: string;
  duration: string;
  createdAt: string;
  rcaApproved: boolean;
};

export type TrendMetric = {
  key: string;
  label: string;
  value: string;
  changeLabel: string;
  positive: boolean;
  tone: string;
  sparkline: { week: number; value: number; label: string }[];
  unit: string;
};

export type CustomerDetailSummary = {
  total: number;
  active: number;
  investigating: number;
  pending: number;
  resolved: number;
};

export function useCustomerDetail(partnerId: string) {
  // Monotonic request token: only the most recently issued fetch may commit
  // results. Guards both unmount and rapid partnerId changes (a slow response
  // for a previous partner can never overwrite the current one).
  const requestIdRef = useRef(0);

  // Workflow config is the single source of truth for state names + metric labels.
  const { config: workflowConfig } = useIncidentWorkflow();

  const [customer, setCustomer] = useState<Customer | null>(null);
  const [rawIncidents, setRawIncidents] = useState<CustomerIncident[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [severityFilter, setSeverityFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");
  const [searchQuery, setSearchQuery] = useState("");

  const fetchData = useCallback(async () => {
    if (!partnerId) return;
    const requestId = ++requestIdRef.current;
    const isStale = () => requestId !== requestIdRef.current;

    setIsLoading(true);
    setError(null);

    try {
      const [customersRes, incidentsRes] = await Promise.all([
        getCustomers({ page: 1, page_size: 200, q: partnerId }),
        getCustomerIncidentHistory(partnerId),
      ]);

      if (isStale()) return;

      const found =
        customersRes.customers.find(
          (c) => c.partnerId === partnerId || c.customer_id === partnerId
        ) ?? null;

      setCustomer(found);
      setRawIncidents(incidentsRes);
    } catch {
      if (!isStale()) setError("Failed to load customer data");
    } finally {
      if (!isStale()) setIsLoading(false);
    }
  }, [partnerId]);

  useEffect(() => {
    fetchData();
    // Invalidate any in-flight request on unmount or when partnerId changes,
    // so a late-resolving response can't commit stale data.
    return () => {
      requestIdRef.current++;
    };
  }, [fetchData]);

  // ── Normalize incidents ───────────────────────────────────────────────────

  const incidents: CustomerDetailIncident[] = useMemo(
    () =>
      rawIncidents.map((inc) => ({
        id: inc.id,
        displayId: inc.display_id ?? inc.displayId ?? inc.id.slice(0, 8).toUpperCase(),
        title: inc.title,
        severity: inc.severity,
        status: normalizeStatus(inc.current_state ?? inc.state),
        state: inc.current_state ?? inc.state,
        service: inc.service ?? "—",
        startedAt: formatStartedAt(new Date(inc.created_at)),
        duration: formatDuration(inc.created_at, inc.updated_at, inc.current_state ?? inc.state),
        createdAt: inc.created_at,
        rcaApproved: inc.rca_approved ?? false,
      })),
    [rawIncidents]
  );

  // ── Summary metrics ───────────────────────────────────────────────────────

  const summary: CustomerDetailSummary = useMemo(() => {
    let active = 0;
    let investigating = 0;
    let pending = 0;
    let resolved = 0;

    incidents.forEach((inc) => {
      // An incident is "done" only once it reaches the terminal closed state.
      // Everything else (investigating, mitigating, monitoring, and even a
      // non-closed "resolved") is still open and counts as active.
      //
      // `active` is the umbrella for all open incidents; `investigating` and
      // `pending` are mutually-exclusive sub-buckets of it, so by construction
      // active === investigating + pending. We bucket on the normalized status
      // (not the raw state) so the labels stay correct as workflow states grow:
      //   - "Investigating" (investigating / mitigating) → investigating
      //   - anything else still open (monitoring, resolved-not-closed) → pending
      const isClosed = (inc.state ?? "").toLowerCase().trim() === "closed";
      if (isClosed) {
        resolved++;
        return;
      }
      active++;
      if (inc.status === "Investigating") {
        investigating++;
      } else {
        pending++;
      }
    });

    return { total: incidents.length, active, investigating, pending, resolved };
  }, [incidents]);

  // ── Trend metrics — derived from real state timings via the workflow config ──
  // For every incident we reconstruct its lifecycle timestamps from its
  // StateTimingRecord[] and run the same computeLifecycleMetrics() the incident
  // detail page uses. This yields per-stage durations labelled by the workflow's
  // own timingLabels (MTTA/MTTI/MTTM/MTTR, etc.) — no hardcoded state names, no
  // keyword guessing, no fabrication. A metric appears only if at least one
  // incident has real data for it.

  const trends: TrendMetric[] = useMemo(() => {
    if (!workflowConfig.loaded || workflowConfig.states.length === 0) return [];

    // Aggregate real per-stage durations across incidents, preserving config order.
    const orderedLabels: string[] = [];
    const samplesByLabel = new Map<string, MetricSample[]>();

    for (const inc of rawIncidents) {
      const timestamps = extractLifecycleTimestamps(inc.created_at, workflowConfig, inc.stateTimingRecords);
      const metrics = computeLifecycleMetrics(timestamps, workflowConfig);
      for (const metric of metrics) {
        if (!samplesByLabel.has(metric.label)) {
          samplesByLabel.set(metric.label, []);
          orderedLabels.push(metric.label);
        }
        if (metric.valueMs != null && metric.valueMs > 0) {
          samplesByLabel.get(metric.label)!.push({
            createdAt: inc.created_at,
            value: Math.round(metric.valueMs / 60000),
          });
        }
      }
    }

    return orderedLabels
      .map((label, i) => {
        const samples = samplesByLabel.get(label) ?? [];
        if (samples.length === 0) return null; // no real data → don't show a card
        return {
          key: label.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
          label,
          value: formatMinutes(mean(samples.map((s) => s.value))),
          changeLabel: periodDelta(samples),
          positive: true,
          tone: METRIC_TONES[i % METRIC_TONES.length],
          sparkline: buildSparklinePoints(samples),
          unit: "min",
        } as TrendMetric;
      })
      .filter((m): m is TrendMetric => m !== null);
  }, [rawIncidents, workflowConfig]);

  // ── Filtered all-incidents table ──────────────────────────────────────────

  const filteredIncidents = useMemo(() => {
    return incidents.filter((inc) => {
      if (severityFilter !== "All" && inc.severity !== severityFilter) return false;
      if (statusFilter !== "All" && inc.status !== statusFilter) return false;
      if (searchQuery) {
        const q = searchQuery.toLowerCase();
        if (!inc.title.toLowerCase().includes(q) && !inc.displayId.toLowerCase().includes(q)) return false;
      }
      return true;
    });
  }, [incidents, severityFilter, statusFilter, searchQuery]);

  const activeIncidents = useMemo(() => incidents.filter((inc) => isActive(inc.state)), [incidents]);

  const lastIncidentLabel = useMemo(() => {
    if (incidents.length === 0) return "No incidents";
    const sorted = [...incidents].sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime());
    const diffMs = Date.now() - new Date(sorted[0].createdAt).getTime();
    const diffH = Math.floor(diffMs / 3600000);
    if (diffH < 1) return "< 1h ago";
    if (diffH < 24) return `${diffH}h ago`;
    return `${Math.floor(diffH / 24)}d ago`;
  }, [incidents]);

  return {
    customer,
    isLoading,
    error,
    summary,
    trends,
    incidents,
    activeIncidents,
    filteredIncidents,
    lastIncidentLabel,
    searchQuery,
    setSearchQuery,
    severityFilter,
    setSeverityFilter,
    statusFilter,
    setStatusFilter,
    refetch: fetchData,
  };
}
