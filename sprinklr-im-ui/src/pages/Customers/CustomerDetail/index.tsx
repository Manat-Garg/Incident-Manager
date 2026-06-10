import { useState, useEffect, useCallback, useRef, useMemo } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { getCustomers, getCustomerIncidentHistory } from "../../../api/endpoints/customers";
import { Customer } from "../../../types/customer";
import { CustomerIncident } from "../../../types/incident";
import { formatStartedAt } from "../../../utils/dates";
import { severityBadgeColor } from "../../../features/incidents/utils/formatters";
import { rawStateToDisplayLabel } from "../../../features/incidents/constants/statusMapping";
import Breadcrumbs from "../../../components/navigation/Breadcrumbs";
import "./CustomerDetail.css";

/* ── Helpers ─────────────────────────────────────── */
function durationMs(inc: CustomerIncident): number {
  const start = new Date(inc.created_at).getTime();
  const end = new Date(inc.updated_at ?? inc.created_at).getTime();
  return Math.max(0, end - start);
}

function fmtMs(ms: number): string {
  const m = Math.floor(ms / 60000);
  if (m < 60) return `${m}m`;
  const h = Math.floor(m / 60), r = m % 60;
  return r > 0 ? `${h}h ${r}m` : `${h}h`;
}

function timeAgo(dateStr: string): string {
  const ms = Date.now() - new Date(dateStr).getTime();
  const m = Math.floor(ms / 60000);
  if (m < 1) return "just now";
  if (m < 60) return `${m}m ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h}h ago`;
  return `${Math.floor(h / 24)}d ago`;
}

function isActive(inc: CustomerIncident): boolean {
  const s = (inc.state ?? "").toLowerCase();
  return s === "investigating" || s === "mitigating";
}
function isPending(inc: CustomerIncident): boolean {
  return (inc.state ?? "").toLowerCase() === "monitoring";
}
function isResolved(inc: CustomerIncident): boolean {
  const s = (inc.state ?? "").toLowerCase();
  return s === "resolved" || s === "closed";
}

function incLabel(inc: CustomerIncident): string {
  return inc.displayId ?? inc.id.slice(-6);
}

function stateSeconds(inc: CustomerIncident, state: string): number {
  const rec = (inc.stateTimingRecords ?? []).find((r) => r.state === state);
  return rec?.duration_seconds ?? 0;
}

function initials(name: string): string {
  const words = name.replace(/[^a-zA-Z0-9 ]/g, " ").trim().split(/\s+/);
  if (words.length === 1) return words[0].slice(0, 2).toUpperCase();
  return (words[0][0] + words[words.length - 1][0]).toUpperCase();
}

const AVATAR_COLORS = [
  { bg: "#E3F2FD", fg: "#1565C0" }, { bg: "#E8F5E9", fg: "#2E7D32" },
  { bg: "#FFF3E0", fg: "#E65100" }, { bg: "#F3E5F5", fg: "#6A1B9A" },
  { bg: "#E0F2F1", fg: "#00695C" }, { bg: "#FFF8E1", fg: "#F57F17" },
];
function avatarColor(s: string) {
  let h = 0;
  for (let i = 0; i < s.length; i++) h = ((h << 5) - h + s.charCodeAt(i)) | 0;
  return AVATAR_COLORS[Math.abs(h) % AVATAR_COLORS.length];
}

/* ── Sparkline ───────────────────────────────────── */
function Sparkline({ values, color }: { values: number[]; color: string }) {
  if (values.length < 2) return null;
  const max = Math.max(...values, 1);
  const W = 72; const H = 24;
  const pts = values
    .map((v, i) => `${(i / (values.length - 1)) * W},${H - (v / max) * (H - 2) + 1}`)
    .join(" ");
  return (
    <svg width={W} height={H} className="cd-sparkline" aria-hidden>
      <polyline points={pts} fill="none" stroke={color} strokeWidth="1.8"
        strokeLinejoin="round" strokeLinecap="round" />
    </svg>
  );
}

/* ── Trend direction arrow ───────────────────────── */
function TrendArrow({ points }: { points: { y: number }[] }) {
  if (points.length < 3) return null;
  const first = points.slice(0, Math.ceil(points.length / 2)).reduce((a, p) => a + p.y, 0) / Math.ceil(points.length / 2);
  const last  = points.slice(-Math.ceil(points.length / 2)).reduce((a, p) => a + p.y, 0) / Math.ceil(points.length / 2);
  const pct = first > 0 ? ((last - first) / first) * 100 : 0;
  if (Math.abs(pct) < 5) return null;
  const improving = last < first; // lower = better for time metrics
  return (
    <span className={`cd-trend-arrow ${improving ? "cd-trend-down" : "cd-trend-up"}`}>
      {improving ? "↓" : "↑"} {Math.abs(Math.round(pct))}%
    </span>
  );
}

/* ── Interactive trend chart ─────────────────────── */
function TrendChart({ label, avgLabel, color, points }: {
  label: string; avgLabel: string; color: string;
  points: { x: string; y: number }[];
}) {
  const [hover, setHover] = useState<number | null>(null);
  const max = Math.max(...points.map((p) => p.y), 1);
  const W = 300; const H = 90; const PAD = 6;
  const avg = points.length ? Math.round(points.reduce((a, p) => a + p.y, 0) / points.length) : 0;
  const avgY = PAD + (1 - avg / max) * (H - PAD * 2);

  return (
    <div className="cd-trend-card table-card">
      <div className="cd-trend-header">
        <div>
          <span className="cd-trend-label">{label}</span>
          <div className="cd-trend-meta">
            <span className="cd-trend-avg" style={{ color }}>{avgLabel}</span>
            <TrendArrow points={points} />
          </div>
        </div>
      </div>
      {points.length < 2 ? (
        <div className="cd-trend-empty muted-text">Not enough resolved incidents</div>
      ) : (
        <svg viewBox={`0 0 ${W} ${H + 20}`} className="cd-trend-svg" onMouseLeave={() => setHover(null)}>
          {/* grid */}
          {[0, 0.5, 1].map((f) => (
            <line key={f} x1={PAD} y1={PAD + (1 - f) * (H - PAD * 2)}
              x2={W - PAD} y2={PAD + (1 - f) * (H - PAD * 2)}
              stroke="var(--surface-border)" strokeWidth="1" strokeDasharray="3,3" />
          ))}
          {/* avg line */}
          <line x1={PAD} y1={avgY} x2={W - PAD} y2={avgY}
            stroke={color} strokeWidth="1" strokeDasharray="4,4" opacity="0.35" />
          {/* area */}
          <polygon
            points={[
              ...points.map((p, i) => {
                const x = PAD + (i / (points.length - 1)) * (W - PAD * 2);
                const y = PAD + (1 - p.y / max) * (H - PAD * 2);
                return `${x},${y}`;
              }),
              `${W - PAD},${H}`, `${PAD},${H}`,
            ].join(" ")}
            fill={`url(#grad-${color.replace(/[^a-z0-9]/gi, "")})`} opacity="0.12"
          />
          {/* gradient def */}
          <defs>
            <linearGradient id={`grad-${color.replace(/[^a-z0-9]/gi, "")}`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={color} stopOpacity="1" />
              <stop offset="100%" stopColor={color} stopOpacity="0" />
            </linearGradient>
          </defs>
          {/* line */}
          <polyline
            points={points.map((p, i) => {
              const x = PAD + (i / (points.length - 1)) * (W - PAD * 2);
              const y = PAD + (1 - p.y / max) * (H - PAD * 2);
              return `${x},${y}`;
            }).join(" ")}
            fill="none" stroke={color} strokeWidth="2.5"
            strokeLinejoin="round" strokeLinecap="round"
          />
          {/* dots */}
          {points.map((p, i) => {
            const x = PAD + (i / (points.length - 1)) * (W - PAD * 2);
            const y = PAD + (1 - p.y / max) * (H - PAD * 2);
            const isHov = hover === i;
            return (
              <g key={i} onMouseEnter={() => setHover(i)} style={{ cursor: "pointer" }}>
                {isHov && (
                  <circle cx={x} cy={y} r={12} fill={color} opacity="0.12" />
                )}
                <circle cx={x} cy={y} r={isHov ? 5 : 3.5}
                  fill={color} stroke="var(--surface)" strokeWidth="2"
                  style={{ transition: "r 0.1s" }} />
                {isHov && (
                  <g>
                    <rect x={Math.min(Math.max(x - 30, 0), W - 68)} y={y - 32} width={68} height={22}
                      rx="4" fill="var(--surface)" stroke="var(--surface-border)" strokeWidth="1"
                      filter="drop-shadow(0 2px 4px rgba(0,0,0,0.08))" />
                    <text x={Math.min(Math.max(x, 34), W - 34)} y={y - 17} textAnchor="middle"
                      fontSize="10" fill="var(--text-strong)" fontWeight="700">
                      {p.x}
                    </text>
                    <text x={Math.min(Math.max(x, 34), W - 34)} y={y - 6} textAnchor="middle"
                      fontSize="9" fill={color} fontWeight="600">
                      {p.y}m
                    </text>
                  </g>
                )}
                <text x={x} y={H + 15} textAnchor="middle" fontSize="8" fill="var(--text-soft)">
                  {p.x}
                </text>
              </g>
            );
          })}
        </svg>
      )}
    </div>
  );
}

/* ── Severity bar ────────────────────────────────── */
function SeverityBar({ incidents }: { incidents: CustomerIncident[] }) {
  const counts: Record<string, number> = { SEV1: 0, SEV2: 0, SEV3: 0, SEV4: 0 };
  incidents.forEach((i) => { const s = (i.severity ?? "").toUpperCase(); if (s in counts) counts[s]++; });
  const total = incidents.length || 1;
  const colors: Record<string, string> = { SEV1: "#f87171", SEV2: "#f59e0b", SEV3: "#34d399", SEV4: "#4f7df3" };
  return (
    <div className="cd-sev-wrap">
      <div className="cd-sev-bar">
        {Object.entries(counts).map(([k, v]) => v > 0 ? (
          <div key={k} className="cd-sev-seg" title={`${k}: ${v} (${Math.round((v / total) * 100)}%)`}
            style={{ width: `${(v / total) * 100}%`, background: colors[k] }} />
        ) : null)}
      </div>
      <div className="cd-sev-legend">
        {Object.entries(counts).map(([k, v]) => (
          <span key={k} className="cd-sev-item">
            <span className="cd-sev-dot" style={{ background: colors[k] }} />
            {k} <span className="muted-text">({v})</span>
          </span>
        ))}
      </div>
    </div>
  );
}

/* ── Status badge ────────────────────────────────── */
function StatusBadge({ state }: { state: string }) {
  const label = rawStateToDisplayLabel(state);
  const cls = label === "Investigating" ? "orange"
    : label === "Resolved" ? "green"
    : label === "Pending" ? "purple"
    : "blue";
  return <span className={`badge ${cls}`}>{label}</span>;
}

/* ── Skeleton row ────────────────────────────────── */
function SkeletonRows({ count = 4 }: { count?: number }) {
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i} className="cd-skeleton-row">
          {Array.from({ length: 7 }).map((__, j) => (
            <td key={j}><span className="cd-skeleton-cell" style={{ width: `${40 + (j * 13) % 40}%` }} /></td>
          ))}
        </tr>
      ))}
    </>
  );
}

/* ── Incidents by Month bar chart ───────────────── */
function MonthlyChart({ incidents }: { incidents: CustomerIncident[] }) {
  const [hover, setHover] = useState<number | null>(null);
  const months = useMemo(() => {
    const now = new Date();
    return Array.from({ length: 6 }, (_, i) => {
      const d = new Date(now.getFullYear(), now.getMonth() - 5 + i, 1);
      const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
      const label = d.toLocaleString("en-US", { month: "short" });
      const count = incidents.filter((inc) => inc.created_at?.startsWith(key)).length;
      return { key, label, count };
    });
  }, [incidents]);

  const max = Math.max(...months.map((m) => m.count), 1);
  const W = 300; const H = 80; const barW = 32; const gap = (W - months.length * barW) / (months.length + 1);

  return (
    <div className="table-card cd-monthly-card">
      <div className="table-header">
        <h3>Incidents by Month</h3>
        <span className="muted-text" style={{ fontSize: "0.78rem" }}>Last 6 months</span>
      </div>
      <div style={{ padding: "12px 16px 14px" }}>
        <svg viewBox={`0 0 ${W} ${H + 22}`} className="cd-bar-chart" onMouseLeave={() => setHover(null)}>
          {months.map((m, i) => {
            const x = gap + i * (barW + gap);
            const barH = Math.max((m.count / max) * H, m.count > 0 ? 4 : 0);
            const y = H - barH;
            const isHov = hover === i;
            return (
              <g key={m.key} onMouseEnter={() => setHover(i)}>
                <rect x={x} y={y} width={barW} height={barH}
                  rx="3" fill={isHov ? "#1565C0" : "#1976d2"} opacity={isHov ? 1 : 0.75}
                  style={{ cursor: "pointer", transition: "fill 0.1s, opacity 0.1s" }} />
                {isHov && m.count > 0 && (
                  <g>
                    <rect x={x - 4} y={y - 24} width={barW + 8} height={18}
                      rx="3" fill="#1565C0" />
                    <text x={x + barW / 2} y={y - 11} textAnchor="middle"
                      fontSize="10" fill="#fff" fontWeight="700">{m.count}</text>
                  </g>
                )}
                <text x={x + barW / 2} y={H + 14} textAnchor="middle"
                  fontSize="9" fill={isHov ? "#1976d2" : "var(--text-soft)"} fontWeight={isHov ? "700" : "400"}>
                  {m.label}
                </text>
              </g>
            );
          })}
        </svg>
      </div>
    </div>
  );
}

/* ── Top Affected Services ───────────────────────── */
function TopServices({ incidents }: { incidents: CustomerIncident[] }) {
  const services = useMemo(() => {
    const counts: Record<string, number> = {};
    incidents.forEach((i) => {
      const s = i.service ?? "Unknown";
      counts[s] = (counts[s] ?? 0) + 1;
    });
    return Object.entries(counts)
      .sort((a, b) => b[1] - a[1])
      .slice(0, 5);
  }, [incidents]);

  const max = services[0]?.[1] ?? 1;

  return (
    <div className="table-card">
      <div className="table-header">
        <h3>Top Affected Services</h3>
        <span className="muted-text" style={{ fontSize: "0.78rem" }}>{services.length} services</span>
      </div>
      <div style={{ padding: "10px 16px 14px" }}>
        {services.length === 0 ? (
          <div className="muted-text" style={{ fontSize: "0.82rem", padding: "16px 0" }}>No data</div>
        ) : (
          <div className="cd-service-list">
            {services.map(([name, count], i) => (
              <div key={name} className="cd-service-row">
                <span className="cd-service-rank">{i + 1}</span>
                <span className="cd-service-name">{name}</span>
                <div className="cd-service-bar-wrap">
                  <div className="cd-service-bar-fill"
                    style={{ width: `${(count / max) * 100}%` }} />
                </div>
                <span className="cd-service-count">{count}</span>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

/* ── CSV export ──────────────────────────────────── */
function exportCSV(incidents: CustomerIncident[], partnerName: string) {
  const headers = ["ID", "Title", "Severity", "Status", "Service", "Started At", "Duration (min)"];
  const rows = incidents.map((inc) => [
    incLabel(inc),
    `"${(inc.title ?? "").replace(/"/g, '""')}"`,
    inc.severity ?? "",
    rawStateToDisplayLabel(inc.state ?? ""),
    inc.service ?? "",
    formatStartedAt(new Date(inc.created_at)),
    Math.round(durationMs(inc) / 60000),
  ]);
  const csv = [headers.join(","), ...rows.map((r) => r.join(","))].join("\n");
  const blob = new Blob([csv], { type: "text/csv" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `incidents-${partnerName.replace(/\s+/g, "-").toLowerCase()}.csv`;
  a.click();
  URL.revokeObjectURL(url);
}

/* ── Page ─────────────────────────────────────────── */
export default function CustomerDetail() {
  const { customerId } = useParams<{ customerId: string }>();
  const navigate = useNavigate();
  const partnerId = decodeURIComponent(customerId ?? "");

  const [customer, setCustomer]   = useState<Customer | null>(null);
  const [incidents, setIncidents] = useState<CustomerIncident[]>([]);
  const [loading, setLoading]     = useState(true);
  const [search, setSearch]       = useState("");
  const [sevFilter, setSevFilter] = useState("All");
  const [statusFilter, setStatusFilter] = useState("All");
  const [activeTab, setActiveTab] = useState<"active" | "all" | "cso">("all");
  const [sortKey, setSortKey] = useState<"created_at" | "severity" | "title" | "service">("created_at");
  const [sortDir, setSortDir] = useState<"asc" | "desc">("desc");
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    if (!partnerId) return;
    abortRef.current?.abort();
    abortRef.current = new AbortController();
    setLoading(true);

    Promise.all([
      getCustomers({ q: partnerId, page_size: 20 }),
      getCustomerIncidentHistory(partnerId),
    ]).then(([cusResult, incs]) => {
      const found = cusResult.customers.find(
        (c) => c.partnerId === partnerId || c.id === partnerId
      );
      setCustomer(found ?? null);
      const arr = Array.isArray(incs) ? incs : [];
      setIncidents(arr);
      if (arr.filter(isActive).length > 0) setActiveTab("active");
    }).finally(() => setLoading(false));
  }, [partnerId]);

  const goToIncident = useCallback((id: string) => navigate(`/incident/${id}`), [navigate]);
  const goToRCA      = useCallback((id: string) => navigate(`/incident/${id}/rca`), [navigate]);

  /* ── Derived ── */
  const activeIncs   = incidents.filter(isActive);
  const pendingIncs  = incidents.filter(isPending);
  const resolvedIncs = incidents.filter(isResolved);

  const resolvedSorted = [...resolvedIncs]
    .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())
    .slice(-10);

  function avgMin(getter: (i: CustomerIncident) => number): number {
    const vals = resolvedSorted.map(getter).filter((v) => v > 0);
    if (!vals.length) return 0;
    return Math.round(vals.reduce((a, b) => a + b, 0) / vals.length);
  }

  const mttrPoints = resolvedSorted.map((i) => ({ x: incLabel(i), y: Math.round((stateSeconds(i, "resolved") || stateSeconds(i, "closed")) / 60) }));
  const mttiPoints = resolvedSorted.map((i) => ({ x: incLabel(i), y: Math.round(stateSeconds(i, "investigating") / 60) }));
  const mttmPoints = resolvedSorted.map((i) => ({ x: incLabel(i), y: Math.round(stateSeconds(i, "monitoring") / 60) }));
  const mttaPoints = resolvedSorted.map((i) => ({ x: incLabel(i), y: Math.round(stateSeconds(i, "mitigating") / 60) }));

  const mttrAvg = avgMin((i) => Math.round((stateSeconds(i, "resolved") || stateSeconds(i, "closed")) / 60));
  const mttiAvg = avgMin((i) => Math.round(stateSeconds(i, "investigating") / 60));
  const mttmAvg = avgMin((i) => Math.round(stateSeconds(i, "monitoring") / 60));
  const mttaAvg = avgMin((i) => Math.round(stateSeconds(i, "mitigating") / 60));

  const avgDuration = incidents.length
    ? Math.round(incidents.reduce((a, i) => a + durationMs(i), 0) / incidents.length / 60000)
    : 0;

  const lastIncident = incidents.length
    ? incidents.reduce((a, b) => new Date(a.created_at) > new Date(b.created_at) ? a : b)
    : null;

  const filteredAll = useMemo(() => {
    const q = search.toLowerCase();
    const filtered = incidents.filter((inc) => {
      const mq = !q || (inc.title ?? "").toLowerCase().includes(q) || (inc.displayId ?? "").toLowerCase().includes(q);
      const ms = sevFilter === "All" || (inc.severity ?? "").toUpperCase() === sevFilter;
      const mt = statusFilter === "All" || rawStateToDisplayLabel(inc.state ?? "") === statusFilter;
      return mq && ms && mt;
    });
    return filtered.sort((a, b) => {
      let av = "", bv = "";
      if (sortKey === "created_at") { av = a.created_at ?? ""; bv = b.created_at ?? ""; }
      else if (sortKey === "title") { av = a.title ?? ""; bv = b.title ?? ""; }
      else if (sortKey === "severity") { av = a.severity ?? ""; bv = b.severity ?? ""; }
      else if (sortKey === "service") { av = a.service ?? ""; bv = b.service ?? ""; }
      return sortDir === "asc" ? av.localeCompare(bv) : bv.localeCompare(av);
    });
  }, [incidents, search, sevFilter, statusFilter, sortKey, sortDir]);

  function toggleSort(key: typeof sortKey) {
    if (sortKey === key) setSortDir((d) => d === "asc" ? "desc" : "asc");
    else { setSortKey(key); setSortDir("asc"); }
  }

  const displayName = customer?.partner ?? partnerId;
  const av = avatarColor(displayName);

  /* ── Incident table ── */
  function SortTh({ col, label }: { col: typeof sortKey; label: string }) {
    const active = sortKey === col;
    return (
      <th className="cd-th-sort" onClick={() => toggleSort(col)}>
        {label}{" "}
        <span style={{ opacity: active ? 1 : 0.3, fontSize: "0.65rem" }}>
          {active && sortDir === "asc" ? "▲" : "▼"}
        </span>
      </th>
    );
  }

  function IncidentTable({ rows, showRCA = false }: { rows: CustomerIncident[]; showRCA?: boolean }) {
    return (
      <table className="table">
        <thead><tr>
          <th>ID</th>
          <SortTh col="title" label="Title" />
          <SortTh col="severity" label="Severity" />
          <th>Status</th>
          <SortTh col="service" label="Service" />
          <SortTh col="created_at" label="Started" />
          <th>Duration</th>
          {showRCA && <th>RCA</th>}
        </tr></thead>
        <tbody>
          {rows.map((inc) => (
            <tr key={inc.id} className="cd-clickable" onClick={() => goToIncident(inc.id)}>
              <td><span className="link-text">{incLabel(inc)}</span></td>
              <td className="cd-title-cell">{inc.title}</td>
              <td><span className={`badge ${severityBadgeColor(inc.severity ?? "")}`}>{inc.severity}</span></td>
              <td><StatusBadge state={inc.state ?? ""} /></td>
              <td><span className="cd-service-chip">{inc.service ?? "—"}</span></td>
              <td className="muted-text">{formatStartedAt(new Date(inc.created_at))}</td>
              <td className="muted-text">{fmtMs(durationMs(inc))}</td>
              {showRCA && (
                <td onClick={(e) => e.stopPropagation()}>
                  {isResolved(inc) && (
                    <button className="link-button" type="button" onClick={() => goToRCA(inc.id)}>RCA</button>
                  )}
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    );
  }

  return (
    <div className="page-content cd-page">
      <Breadcrumbs items={[
        { label: "Home", href: "/" },
        { label: "Customers", href: "/customers" },
        { label: displayName },
      ]} />

      {/* ── Header ── */}
      <header className="cd-header">
        <div className="cd-header-avatar" style={{ background: av.bg, color: av.fg }}>
          {initials(displayName)}
        </div>
        <div className="cd-header-info">
          <div className="cd-header-top">
            <h1 className="cd-header-name">{displayName}</h1>
          </div>
          <div className="cd-meta-row">
            {customer?.env      && <span className="badge blue">{customer.env}</span>}
            {customer?.type     && <span className="badge purple">{customer.type}</span>}
            {customer?.partnerId && <span className="muted-text">ID: {customer.partnerId}</span>}
            {customer?.dns      && <span className="muted-text cd-dns">{customer.dns}</span>}
            {lastIncident && (
              <span className="muted-text">Last incident: {timeAgo(lastIncident.created_at)}</span>
            )}
          </div>
        </div>
      </header>

      {/* ── Stats ── */}
      <div className="cust-stats">
        {[
          { label: "Total Incidents", value: incidents.length, tone: "blue",
            spark: resolvedSorted.map((_, i) => i + 1), color: "var(--accent-blue)" },
          { label: "Active",   value: activeIncs.length,   tone: "red",    spark: null, color: "var(--accent-red)" },
          { label: "Pending",  value: pendingIncs.length,  tone: "purple", spark: null, color: "var(--accent-purple)" },
          { label: "Resolved", value: resolvedIncs.length, tone: "green",
            spark: resolvedSorted.map((_, i) => i + 1), color: "var(--accent-green)" },
          { label: "Avg Duration", value: avgDuration ? `${avgDuration}m` : "—", tone: "orange",
            spark: null, color: "var(--accent-orange)" },
        ].map((m) => (
          <div key={m.label} className={`stat-card ${m.tone} summary-card cd-metric`}>
            <div className="cd-metric-row">
              <div className="summary-value">{loading ? "—" : m.value}</div>
              {m.spark && m.spark.length > 1 && <Sparkline values={m.spark} color={m.color} />}
            </div>
            <div className="summary-label">{m.label}</div>
          </div>
        ))}
      </div>

      {/* ── Trends ── */}
      <div className="section-header" style={{ marginTop: 4 }}>
        <h2 className="cd-section-title">Trends</h2>
        <span className="muted-text" style={{ fontSize: "0.8rem" }}>
          Based on last {resolvedSorted.length} resolved incidents
        </span>
      </div>

      <div className="cd-trends-grid">
        <TrendChart label="MTTR — Mean Time to Resolve"
          avgLabel={mttrAvg ? `${mttrAvg}m avg` : "—"} color="#34d399" points={mttrPoints} />
        <TrendChart label="MTTI — Mean Time to Investigate"
          avgLabel={mttiAvg ? `${mttiAvg}m avg` : "—"} color="#4f7df3" points={mttiPoints} />
        <TrendChart label="MTTM — Mean Time to Mitigate"
          avgLabel={mttmAvg ? `${mttmAvg}m avg` : "—"} color="#f59e0b" points={mttmPoints} />
        <TrendChart label="MTTA — Mean Time to Acknowledge"
          avgLabel={mttaAvg ? `${mttaAvg}m avg` : "—"} color="#7c8cf8" points={mttaPoints} />
      </div>

      <div className="table-card cd-sev-card">
        <div className="table-header"><h3>Severity Distribution</h3></div>
        <div style={{ padding: "14px 20px 18px" }}>
          <SeverityBar incidents={incidents} />
        </div>
      </div>

      {/* ── Analytics row: monthly chart + top services ── */}
      <div className="cd-analytics-row">
        <MonthlyChart incidents={incidents} />
        <TopServices incidents={incidents} />
      </div>

      {/* ── Incident tabs ── */}
      <div className="cd-tabs">
        {[
          { key: "active", label: "Active", count: activeIncs.length },
          { key: "all",    label: "All Incidents", count: incidents.length },
          { key: "cso",    label: "CSO History", count: incidents.length },
        ].map((t) => (
          <button
            key={t.key}
            type="button"
            className={`cd-tab${activeTab === t.key ? " active" : ""}`}
            onClick={() => setActiveTab(t.key as typeof activeTab)}
          >
            {t.label}
            {t.count > 0 && <span className="cd-tab-count">{t.count}</span>}
          </button>
        ))}
      </div>

      {/* ── Active tab ── */}
      {activeTab === "active" && (
        <div className="table-card">
          <div className="table-header">
            <h3>Active Incidents</h3>
            {activeIncs.length > 0 && <span className="cd-live-badge">● LIVE</span>}
          </div>
          {loading ? (
            <table className="table"><tbody><SkeletonRows count={3} /></tbody></table>
          ) : activeIncs.length === 0 ? (
            <div className="cd-empty-state">
              <span className="cd-empty-icon">✓</span>
              <p>No active incidents</p>
            </div>
          ) : (
            <IncidentTable rows={activeIncs} />
          )}
        </div>
      )}

      {/* ── All incidents tab ── */}
      {activeTab === "all" && (
        <div className="table-card">
          <div className="table-header">
            <h3>All Incidents</h3>
            <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
              <span className="muted-text" style={{ fontSize: "0.8rem" }}>
                {filteredAll.length} of {incidents.length}
              </span>
              <button
                className="topbar-button ghost"
                type="button"
                onClick={() => exportCSV(filteredAll, displayName)}
                disabled={filteredAll.length === 0}
              >
                ↓ Export CSV
              </button>
            </div>
          </div>
          <div className="cd-filter-row">
            <div className="search-field" style={{ flex: 1, minWidth: 200 }}>
              <span className="search-icon">
                <svg width="13" height="13" viewBox="0 0 20 20" fill="none">
                  <circle cx="9" cy="9" r="6" stroke="currentColor" strokeWidth="1.8"/>
                  <path d="M14 14l3 3" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/>
                </svg>
              </span>
              <input className="search-input" placeholder="Search by title or ID…"
                value={search} onChange={(e) => setSearch(e.target.value)} />
              {search && (
                <button className="cust-clear" type="button" onClick={() => setSearch("")} aria-label="Clear">×</button>
              )}
            </div>
            <select className="filter-select" value={sevFilter} onChange={(e) => setSevFilter(e.target.value)}>
              <option value="All">All Severity</option>
              <option value="SEV1">SEV1</option><option value="SEV2">SEV2</option>
              <option value="SEV3">SEV3</option><option value="SEV4">SEV4</option>
            </select>
            <select className="filter-select" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
              <option value="All">All Status</option>
              <option value="Investigating">Investigating</option>
              <option value="Pending">Pending</option>
              <option value="Resolved">Resolved</option>
            </select>
          </div>
          {loading ? (
            <table className="table"><tbody><SkeletonRows /></tbody></table>
          ) : filteredAll.length === 0 ? (
            <div className="cd-empty-state muted-text">No incidents match your filters.</div>
          ) : (
            <IncidentTable rows={filteredAll} showRCA />
          )}
        </div>
      )}

      {/* ── CSO History tab ── */}
      {activeTab === "cso" && (
        <div>
          {/* Active CSOs */}
          {activeIncs.length > 0 && (
            <>
              <div className="cso-group">
                <span className="status-pill"><span className="status-dot active" /> Active CSOs</span>
                <span className="muted-text">{activeIncs.length} open</span>
              </div>
              <div className="cso-card-list">
                {activeIncs.map((inc) => (
                  <div key={inc.id} className="cso-card-item cd-cso-card"
                    style={{ borderLeftColor: inc.severity === "SEV1" ? "#f87171" : inc.severity === "SEV2" ? "#f59e0b" : "#4f7df3", cursor: "pointer" }}
                    onClick={() => goToIncident(inc.id)}
                  >
                    <div>
                      <div className="cso-card-title">
                        <span className="link-text">{incLabel(inc)}</span>
                        <span className={`badge ${severityBadgeColor(inc.severity ?? "")}`}>{inc.severity}</span>
                        <StatusBadge state={inc.state ?? ""} />
                        <span className="cd-time-ago">{timeAgo(inc.created_at)}</span>
                      </div>
                      <div className="cso-card-name">{inc.title}</div>
                      <div className="cso-card-meta">
                        {formatStartedAt(new Date(inc.created_at))} · {inc.service ?? "—"} · {fmtMs(durationMs(inc))}
                      </div>
                    </div>
                    <button className="topbar-button ghost" type="button"
                      onClick={(e) => { e.stopPropagation(); goToRCA(inc.id); }}>
                      RCA
                    </button>
                  </div>
                ))}
              </div>
            </>
          )}

          {/* Pending CSOs */}
          {pendingIncs.length > 0 && (
            <>
              <div className="cso-group">
                <span className="status-pill"><span className="status-dot" style={{ background: "#7c8cf8" }} /> Monitoring</span>
                <span className="muted-text">{pendingIncs.length} pending</span>
              </div>
              <div className="cso-card-list">
                {pendingIncs.map((inc) => (
                  <div key={inc.id} className="cso-card-item cd-cso-card"
                    style={{ borderLeftColor: "#7c8cf8", cursor: "pointer" }}
                    onClick={() => goToIncident(inc.id)}
                  >
                    <div>
                      <div className="cso-card-title">
                        <span className="link-text">{incLabel(inc)}</span>
                        <span className={`badge ${severityBadgeColor(inc.severity ?? "")}`}>{inc.severity}</span>
                        <StatusBadge state={inc.state ?? ""} />
                      </div>
                      <div className="cso-card-name">{inc.title}</div>
                      <div className="cso-card-meta">
                        {formatStartedAt(new Date(inc.created_at))} · {inc.service ?? "—"}
                      </div>
                    </div>
                    <button className="topbar-button ghost" type="button"
                      onClick={(e) => { e.stopPropagation(); goToRCA(inc.id); }}>
                      RCA
                    </button>
                  </div>
                ))}
              </div>
            </>
          )}

          {/* Past CSOs */}
          {resolvedIncs.length > 0 && (
            <>
              <div className="cso-group">
                <span className="status-pill"><span className="status-dot resolved" /> Past CSOs</span>
                <span className="muted-text">{resolvedIncs.length} resolved</span>
              </div>
              <div className="table-card">
                <table className="table">
                  <thead><tr>
                    <th>ID</th><th>Title</th><th>Severity</th>
                    <th>Service</th><th>Resolved</th><th>Duration</th><th>RCA</th>
                  </tr></thead>
                  <tbody>
                    {resolvedIncs.map((inc) => (
                      <tr key={inc.id} className="cd-clickable" onClick={() => goToIncident(inc.id)}>
                        <td><span className="link-text">{incLabel(inc)}</span></td>
                        <td className="cd-title-cell">{inc.title}</td>
                        <td><span className={`badge ${severityBadgeColor(inc.severity ?? "")}`}>{inc.severity}</span></td>
                        <td><span className="cd-service-chip">{inc.service ?? "—"}</span></td>
                        <td className="muted-text">{formatStartedAt(new Date(inc.updated_at ?? inc.created_at))}</td>
                        <td className="muted-text">{fmtMs(durationMs(inc))}</td>
                        <td onClick={(e) => e.stopPropagation()}>
                          <button className="link-button" type="button" onClick={() => goToRCA(inc.id)}>RCA</button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </>
          )}

          {incidents.length === 0 && !loading && (
            <div className="cd-empty-state muted-text">No incident history for this customer.</div>
          )}
        </div>
      )}
    </div>
  );
}
