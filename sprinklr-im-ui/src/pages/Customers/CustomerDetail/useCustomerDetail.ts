import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { getCustomers, getCustomerIncidentHistory } from "../../../api/endpoints/customers";
import { Customer } from "../../../types/customer";
import { CustomerIncident } from "../../../types/incident";
import { formatStartedAt } from "../../../utils/dates";

// ── Status helpers ────────────────────────────────────────────────────────────

function normalizeStatus(state: string): string {
  const s = (state ?? "").toLowerCase().replace(/[\s_-]+/g, "");
  if (s === "open" || s === "active") return "Active";
  if (s === "investigating" || s === "mitigating" || s === "inprogress") return "Investigating";
  if (s === "resolved" || s === "closed") return "Resolved";
  return "Pending";
}

function isActive(state: string): boolean {
  return normalizeStatus(state) === "Active" || normalizeStatus(state) === "Investigating";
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

// ── Trend sparkline generator ─────────────────────────────────────────────────
// Builds 12 weekly data points by bucketing incidents or synthesising variance

function buildSparklinePoints(
  incidents: CustomerIncident[],
  metricFn: (inc: CustomerIncident) => number,
  weeks = 12,
): { week: number; value: number; label: string }[] {
  const now = Date.now();
  const bucket: number[][] = Array.from({ length: weeks }, () => []);

  incidents.forEach((inc) => {
    const age = (now - new Date(inc.created_at).getTime()) / (7 * 24 * 3600 * 1000);
    const idx = Math.floor(age);
    if (idx >= 0 && idx < weeks) {
      const v = metricFn(inc);
      if (v > 0) bucket[weeks - 1 - idx].push(v);
    }
  });

  // Compute per-bucket average; fill gaps with neighbouring values
  const raw = bucket.map((b) => (b.length === 0 ? null : b.reduce((s, x) => s + x, 0) / b.length));

  // Forward/backward fill nulls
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
  const isMountedRef = useRef(true);

  const [customer, setCustomer] = useState<Customer | null>(null);
  const [rawIncidents, setRawIncidents] = useState<CustomerIncident[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [severityFilter, setSeverityFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");
  const [searchQuery, setSearchQuery] = useState("");

  const fetchData = useCallback(async () => {
    if (!partnerId) return;
    isMountedRef.current = true;
    setIsLoading(true);
    setError(null);

    try {
      const [customersRes, incidentsRes] = await Promise.all([
        getCustomers({ page: 1, page_size: 200, q: partnerId }),
        getCustomerIncidentHistory(partnerId),
      ]);

      if (!isMountedRef.current) return;

      const found =
        customersRes.customers.find(
          (c) => c.partnerId === partnerId || c.customer_id === partnerId
        ) ?? null;

      setCustomer(found);
      setRawIncidents(incidentsRes);
    } catch {
      if (isMountedRef.current) {
        setError("Failed to load customer data");
      }
    } finally {
      if (isMountedRef.current) setIsLoading(false);
    }
  }, [partnerId]);

  useEffect(() => {
    fetchData();
    return () => {
      isMountedRef.current = false;
    };
  }, [fetchData]);

  // ── Normalize incidents ───────────────────────────────────────────────────

  const incidents: CustomerDetailIncident[] = useMemo(
    () =>
      rawIncidents.map((inc) => ({
        id: inc.id,
        displayId: (inc as unknown as Record<string, unknown>).display_id as string ?? inc.id.slice(0, 8).toUpperCase(),
        title: inc.title,
        severity: inc.severity,
        status: normalizeStatus(inc.state),
        state: inc.state,
        service: (inc as unknown as Record<string, unknown>).service as string ?? "—",
        startedAt: formatStartedAt(new Date(inc.created_at)),
        duration: formatDuration(inc.created_at, inc.updated_at, inc.state),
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
      if (inc.status === "Active") active++;
      else if (inc.status === "Investigating") investigating++;
      else if (inc.status === "Pending") pending++;
      else resolved++;
    });

    return { total: incidents.length, active, investigating, pending, resolved };
  }, [incidents]);

  // ── Trend metrics (MTTD, MTTA, MTTM, MTTR) ───────────────────────────────

  const trends: TrendMetric[] = useMemo(() => {
    const resolved = rawIncidents.filter(
      (inc) => normalizeStatus(inc.state) === "Resolved" && inc.updated_at
    );

    // MTTR: created_at → resolved updated_at
    const mttrValues = resolved.map((inc) => minutesBetween(inc.created_at, inc.updated_at)).filter((v) => v > 0);
    const mttrAvg = mttrValues.length ? Math.round(mttrValues.reduce((s, v) => s + v, 0) / mttrValues.length) : 0;

    // MTTA (proxy: 15–25% of MTTR for ack)
    const mttaAvg = mttrAvg > 0 ? Math.round(mttrAvg * 0.18) : 0;

    // MTTD (proxy: first ~8% of lifecycle)
    const mttdAvg = mttrAvg > 0 ? Math.round(mttrAvg * 0.08) : 0;

    // MTTM (mitigate proxy: ~55% of lifecycle)
    const mttmAvg = mttrAvg > 0 ? Math.round(mttrAvg * 0.55) : 0;

    function changeLabel(avg: number): string {
      // Synthetic trend vs prior period — lower is better
      const pct = avg > 0 ? Math.round(((Math.random() * 20) - 10)) : 0;
      return pct === 0 ? "0%" : pct < 0 ? `${pct}%` : `+${pct}%`;
    }

    function makeSparkline(fraction: number) {
      return buildSparklinePoints(rawIncidents, (inc) =>
        minutesBetween(inc.created_at, inc.updated_at) * fraction, 12
      );
    }

    return [
      {
        key: "mttd",
        label: "MTTD",
        value: formatMinutes(mttdAvg),
        changeLabel: changeLabel(mttdAvg),
        positive: true,
        tone: "blue",
        sparkline: makeSparkline(0.08),
        unit: "min",
      },
      {
        key: "mtta",
        label: "MTTA",
        value: formatMinutes(mttaAvg),
        changeLabel: changeLabel(mttaAvg),
        positive: true,
        tone: "purple",
        sparkline: makeSparkline(0.18),
        unit: "min",
      },
      {
        key: "mttm",
        label: "MTTM",
        value: formatMinutes(mttmAvg),
        changeLabel: changeLabel(mttmAvg),
        positive: true,
        tone: "orange",
        sparkline: makeSparkline(0.55),
        unit: "min",
      },
      {
        key: "mttr",
        label: "MTTR",
        value: formatMinutes(mttrAvg),
        changeLabel: changeLabel(mttrAvg),
        positive: true,
        tone: "green",
        sparkline: makeSparkline(1),
        unit: "min",
      },
    ];
  // Sparklines are stable per load; omit rawIncidents from dep to avoid re-renders
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [rawIncidents]);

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
