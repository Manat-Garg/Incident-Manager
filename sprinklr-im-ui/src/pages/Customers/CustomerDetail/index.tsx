import { useCallback, useMemo, useRef, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import PageLayout from "../../../components/layout/PageLayout";
import { useCustomerDetail, TrendMetric, CustomerDetailIncident } from "./useCustomerDetail";
import { severityBadgeColor } from "../../../features/incidents/utils/formatters";
import { useFormOptions } from "../../../features/incident-form/hooks/useFormOptions";
import "./CustomerDetail.css";

// ── Interactive sparkline ─────────────────────────────────────────────────────

type SparklinePoint = { week: number; value: number; label: string };

const STROKE_BY_TONE: Record<string, string> = {
  blue: "#1976d2", purple: "#7B1FA2", orange: "#FB8C00", green: "#2E7D32",
};

function InteractiveSparkline({ data, tone, unit }: { data: SparklinePoint[]; tone: string; unit: string }) {
  const svgRef = useRef<SVGSVGElement>(null);
  const [hovered, setHovered] = useState<{ x: number; y: number; point: SparklinePoint } | null>(null);

  const W = 180, H = 44, PAD = 4;
  const vals = data.map((d) => d.value);
  const minV = Math.min(...vals);
  const maxV = Math.max(...vals);
  const range = maxV - minV || 1;

  const toX = (i: number) => PAD + (i / Math.max(data.length - 1, 1)) * (W - PAD * 2);
  const toY = (v: number) => H - PAD - ((v - minV) / range) * (H - PAD * 2);

  const path = data.map((pt, i) => {
    const x = toX(i), y = toY(pt.value);
    if (i === 0) return `M${x},${y}`;
    const px = toX(i - 1), py = toY(data[i - 1].value), cpx = (x - px) / 3;
    return `C${px + cpx},${py} ${x - cpx},${y} ${x},${y}`;
  }).join(" ");

  const areaPath = data.length > 1
    ? `${path} L${toX(data.length - 1)},${H} L${toX(0)},${H} Z`
    : "";

  const stroke = STROKE_BY_TONE[tone] ?? "#1976d2";

  const handleMouseMove = useCallback((e: React.MouseEvent<SVGSVGElement>) => {
    const svg = svgRef.current;
    if (!svg || data.length === 0) return;
    const rect = svg.getBoundingClientRect();
    const mx = ((e.clientX - rect.left) / rect.width) * W;
    let ci = 0, cd = Infinity;
    data.forEach((_, i) => { const d = Math.abs(toX(i) - mx); if (d < cd) { cd = d; ci = i; } });
    const pt = data[ci];
    setHovered({ x: toX(ci), y: toY(pt.value), point: pt });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [data]);

  function fmtVal(v: number): string {
    if (v <= 0) return "—";
    if (v < 60) return `${Math.round(v)}${unit}`;
    const h = Math.floor(v / 60), m = Math.round(v % 60);
    return m === 0 ? `${h}h` : `${h}h ${m}m`;
  }

  if (data.length === 0) return <div className="cd-spark-empty">No data</div>;

  return (
    <div className="cd-spark-wrap">
      <svg ref={svgRef} viewBox={`0 0 ${W} ${H}`} className="cd-spark-svg" aria-hidden="true"
        onMouseMove={handleMouseMove} onMouseLeave={() => setHovered(null)}>
        <defs>
          <linearGradient id={`cdg-${tone}`} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor={stroke} stopOpacity="0.15" />
            <stop offset="100%" stopColor={stroke} stopOpacity="0" />
          </linearGradient>
        </defs>
        {areaPath && <path d={areaPath} fill={`url(#cdg-${tone})`} />}
        <path d={path} fill="none" stroke={stroke} strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
        {data.map((pt, i) => (
          <circle key={i} cx={toX(i)} cy={toY(pt.value)}
            r={hovered?.point.week === pt.week ? 3.5 : 1.5}
            fill={stroke} opacity={hovered?.point.week === pt.week ? 1 : 0.3}
            style={{ transition: "r 0.1s, opacity 0.1s" }} />
        ))}
        {hovered && (
          <line x1={hovered.x} y1={PAD} x2={hovered.x} y2={H - PAD}
            stroke={stroke} strokeWidth="1" strokeDasharray="3,2" opacity="0.4" />
        )}
      </svg>
      {hovered && (
        <div className="cd-spark-tip" style={{
          left: `${(hovered.x / W) * 100}%`,
          transform: hovered.x > W * 0.65 ? "translateX(-100%)" : "translateX(-50%)",
        }}>
          <div className="cd-tip-week">{hovered.point.label}</div>
          <div className="cd-tip-val" style={{ color: stroke }}>{fmtVal(hovered.point.value)}</div>
        </div>
      )}
    </div>
  );
}

// ── Trend card ────────────────────────────────────────────────────────────────

function TrendCard({ metric }: { metric: TrendMetric }) {
  const isDown = metric.changeLabel.startsWith("-");
  return (
    <div className="cd-trend-card">
      <div className="cd-trend-header">
        <span className="cd-trend-label">{metric.label}</span>
        {metric.changeLabel && (
          <span className={`cd-trend-delta ${isDown ? "good" : "warn"}`}>{metric.changeLabel}</span>
        )}
      </div>
      <div className="cd-trend-value">{metric.value}</div>
      <InteractiveSparkline data={metric.sparkline} tone={metric.tone} unit={metric.unit} />
      <div className="cd-trend-foot">Avg · last 12 wks</div>
    </div>
  );
}

// ── Volume bar chart ──────────────────────────────────────────────────────────

function VolumeChart({ incidents }: { incidents: CustomerDetailIncident[] }) {
  const [hov, setHov] = useState<number | null>(null);
  const WEEKS = 12;
  const now = Date.now();

  const buckets = useMemo(() => {
    const b = Array.from({ length: WEEKS }, (_, i) => {
      const d = new Date(now - (WEEKS - 1 - i) * 7 * 24 * 3600 * 1000);
      return { label: d.toLocaleDateString("en-US", { month: "short", day: "numeric" }), total: 0, active: 0, resolved: 0 };
    });
    incidents.forEach((inc) => {
      const age = (now - new Date(inc.createdAt).getTime()) / (7 * 24 * 3600 * 1000);
      const idx = WEEKS - 1 - Math.floor(age);
      if (idx >= 0 && idx < WEEKS) {
        b[idx].total++;
        if (inc.status === "Resolved") b[idx].resolved++;
        else b[idx].active++;
      }
    });
    return b;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [incidents]);

  const maxT = Math.max(...buckets.map((b) => b.total), 1);

  return (
    <div className="cd-vol-chart">
      <div className="cd-vol-header">
        <span className="cd-vol-title">Incident Volume</span>
        <span className="cd-vol-sub">Last 12 weeks</span>
        <div className="cd-vol-legend">
          <span className="cd-leg-dot cd-leg-resolved" /><span className="cd-leg-text">Resolved</span>
          <span className="cd-leg-dot cd-leg-active" /><span className="cd-leg-text">Active / Open</span>
        </div>
      </div>
      <div className="cd-vol-bars">
        {buckets.map((b, i) => (
          <div key={i} className="cd-vol-col" onMouseEnter={() => setHov(i)} onMouseLeave={() => setHov(null)}>
            {hov === i && b.total > 0 && (
              <div className="cd-bar-tip">
                <div className="cd-tip-week">{b.label}</div>
                <div className="cd-tip-row"><span className="cd-dot-a" /> Active: {b.active}</div>
                <div className="cd-tip-row"><span className="cd-dot-r" /> Resolved: {b.resolved}</div>
                <div className="cd-tip-total">Total: {b.total}</div>
              </div>
            )}
            <div
              className={`cd-vol-bar${hov === i ? " hov" : ""}${b.total === 0 ? " empty" : ""}`}
              style={{ height: `${Math.max((b.total / maxT) * 100, b.total > 0 ? 5 : 0)}%` }}
            >
              {b.active > 0 && b.total > 0 && (
                <div className="cd-vol-bar-a" style={{ height: `${(b.active / b.total) * 100}%` }} />
              )}
            </div>
            {i % 3 === 0 && <div className="cd-vol-lbl">{b.label.split(" ")[0]}</div>}
          </div>
        ))}
      </div>
    </div>
  );
}

// ── Status chip ───────────────────────────────────────────────────────────────

function StatusChip({ status }: { status: string }) {
  return (
    <span className={`cd-status-chip cd-s-${status.toLowerCase().replace(/\s+/g, "")}`}>
      <span className="cd-s-dot" />{status}
    </span>
  );
}

function SevBadge({ sev }: { sev: string }) {
  return <span className={`badge ${severityBadgeColor(sev)}`}>{sev}</span>;
}

// ── Incident card ─────────────────────────────────────────────────────────────

function IncidentCard({
  inc,
  onNav,
  showRca,
}: {
  inc: CustomerDetailIncident;
  onNav: (id: string) => void;
  showRca?: boolean;
}) {
  const handleRca = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      onNav(`${inc.id}?tab=rca`);
    },
    [inc.id, onNav]
  );

  return (
    <div
      className="cd-inc-card"
      role="button"
      tabIndex={0}
      aria-label={`Open incident ${inc.displayId}`}
      onClick={() => onNav(inc.id)}
      onKeyDown={(e) => (e.key === "Enter" || e.key === " ") && onNav(inc.id)}
    >
      <div className="cd-inc-card-top">
        <span className="cd-mono">{inc.displayId}</span>
        <SevBadge sev={inc.severity} />
        <StatusChip status={inc.status} />
        {showRca && (
          <button
            className={`cd-rca-btn${inc.rcaApproved ? " approved" : ""}`}
            type="button"
            onClick={handleRca}
            title="Open RCA tab"
          >
            {inc.rcaApproved ? "RCA ✓" : "RCA"}
          </button>
        )}
      </div>
      <div className="cd-inc-card-title">{inc.title}</div>
      <div className="cd-inc-card-meta">
        <span>{inc.service}</span>
        <span className="cd-meta-sep">·</span>
        <span>{inc.startedAt}</span>
        <span className="cd-meta-sep">·</span>
        <span>{inc.duration}</span>
      </div>
    </div>
  );
}

// ── Skeleton ──────────────────────────────────────────────────────────────────

function Skeleton() {
  return (
    <div className="cd-skel-wrap">
      {[60, 40, 80].map((w, i) => (
        <div key={i} className="cd-skel-block">
          <div className="cd-skel-line" style={{ width: `${w}%` }} />
          <div className="cd-skel-line" style={{ width: "40%" }} />
          <div className="cd-skel-line" style={{ width: "25%" }} />
        </div>
      ))}
    </div>
  );
}

// ── Main page ─────────────────────────────────────────────────────────────────

export default function CustomerDetail() {
  const { customerId } = useParams<{ customerId: string }>();
  const navigate = useNavigate();
  const partnerId = decodeURIComponent(customerId ?? "");

  const {
    customer, isLoading, error, summary, trends,
    activeIncidents, filteredIncidents, incidents,
    lastIncidentLabel,
    severityFilter, setSeverityFilter,
  } = useCustomerDetail(partnerId);
  const { severityOptions } = useFormOptions();

  // "active" | "all" tab inside the Incidents section
  const [incTab, setIncTab] = useState<"active" | "all">("active");

  const onNav = useCallback((id: string) => {
    if (id.includes("?tab=rca")) navigate(`/incident/${id.replace("?tab=rca", "")}?tab=rca`);
    else navigate(`/incident/${id}`);
  }, [navigate]);

  const displayName = customer?.partner ?? customer?.name ?? partnerId;
  const partnerType = customer?.type ?? "Enterprise";

  const summaryCards = [
    { label: "Total",    value: summary.total,    cls: "v-total" },
    { label: "Active",   value: summary.active,   cls: "v-active" },
    { label: "Resolved", value: summary.resolved, cls: "v-resolved" },
  ];

  const customerSeverityOptions = useMemo(() => {
    const options = new Map(severityOptions.map((opt) => [opt.key, opt.label]));
    incidents.forEach((inc) => {
      if (inc.severity && !options.has(inc.severity)) {
        options.set(inc.severity, inc.severity);
      }
    });
    return Array.from(options, ([key, label]) => ({ key, label }));
  }, [incidents, severityOptions]);

  const displayedActiveIncidents = useMemo(
    () => activeIncidents.filter((inc) => severityFilter === "All" || inc.severity === severityFilter),
    [activeIncidents, severityFilter]
  );

  return (
    <PageLayout
      breadcrumbs={[
        { label: "Home", href: "/" },
        { label: "Customers", href: "/customers" },
        { label: displayName },
      ]}
      header={{
        title: displayName,
        metadata: (
          <>
            <span className="tag-pill customer">{partnerType}</span>
            {customer?.env && (
              <span className={`badge ${customer.env.toLowerCase().startsWith("prod") ? "blue" : "green"}`}>
                {customer.env}
              </span>
            )}
            {customer?.partnerId && <span className="cd-pid">#{customer.partnerId}</span>}
            <span className="muted-text">Last incident: {lastIncidentLabel}</span>
          </>
        ),
      }}
      className="customer-detail cd-page"
    >
      {isLoading ? (
        <Skeleton />
      ) : error ? (
        <div className="cd-err" role="alert">{error}</div>
      ) : (
        <>
          {/* ① Summary strip */}
          <div className="cd-strip" role="region" aria-label="Incident summary">
            {summaryCards.map((c) => (
              <div key={c.label} className="cd-strip-card">
                <div className={`cd-strip-val ${c.cls}`}>{c.value}</div>
                <div className="cd-strip-lbl">{c.label}</div>
              </div>
            ))}
          </div>

          {/* ② Trends */}
          <section className="cd-card" aria-label="Trends">
            <div className="cd-sec-hdr">
              <div>
                <h2 className="cd-sec-title">Trends</h2>
                <p className="cd-sec-sub">Hover charts to explore weekly data</p>
              </div>
            </div>
            <div className="cd-trends-grid">
              {trends.map((m) => <TrendCard key={m.key} metric={m} />)}
            </div>
            <VolumeChart incidents={incidents} />
          </section>

          {/* ③ Incidents — Active / All Incidents tabs */}
          <section className="cd-card" aria-label="Incidents">
            <div className="cd-sec-hdr">
              <h2 className="cd-sec-title">Incidents</h2>
              {incTab === "active" && displayedActiveIncidents.length > 0 && (
                <span className="cd-live-chip"><span className="cd-live-dot" />LIVE</span>
              )}
            </div>

            {/* Tab bar */}
            <nav className="incident-tabs cd-inc-tabs">
              <button
                type="button"
                className={`incident-tab-link${incTab === "active" ? " active" : ""}`}
                onClick={() => setIncTab("active")}
              >
                <span className="incident-tab-label">
                  Active Incidents
                  <span className={`cd-tab-badge${incTab === "active" ? " active" : ""}`}>
                    {displayedActiveIncidents.length}
                  </span>
                </span>
              </button>
              <button
                type="button"
                className={`incident-tab-link${incTab === "all" ? " active" : ""}`}
                onClick={() => setIncTab("all")}
              >
                <span className="incident-tab-label">
                  All Incidents
                  <span className={`cd-tab-badge${incTab === "all" ? " active" : ""}`}>
                    {filteredIncidents.length}
                  </span>
                </span>
              </button>
            </nav>

            <div className="cd-ctrl-row" aria-label="Incident filters">
              <select
                className="cd-filter-select"
                value={severityFilter}
                onChange={(event) => setSeverityFilter(event.target.value)}
                aria-label="Filter incidents by severity"
              >
                <option value="All">All Severity</option>
                {customerSeverityOptions.map((opt) => (
                  <option key={opt.key} value={opt.key}>{opt.label}</option>
                ))}
              </select>
            </div>

            {/* Active tab panel */}
            {incTab === "active" && (
              displayedActiveIncidents.length === 0 ? (
                severityFilter === "All" ? (
                  <div className="cd-ok-banner">
                    <span className="cd-ok-icon">✓</span> All systems operational for this partner
                  </div>
                ) : (
                  <div className="cd-ok-banner">No active incidents match this severity.</div>
                )
              ) : (
                <div className="cd-inc-card-list">
                  {displayedActiveIncidents.map((inc) => (
                    <IncidentCard key={inc.id} inc={inc} onNav={onNav} />
                  ))}
                </div>
              )
            )}

            {/* All incidents tab panel — scrollable cards */}
            {incTab === "all" && (
              filteredIncidents.length === 0 ? (
                <div className="cd-ok-banner">No incidents found for this partner.</div>
              ) : (
                <div className="cd-inc-card-list">
                  {filteredIncidents.map((inc) => (
                    <IncidentCard key={inc.id} inc={inc} onNav={onNav} />
                  ))}
                </div>
              )
            )}
          </section>

        </>
      )}
    </PageLayout>
  );
}
