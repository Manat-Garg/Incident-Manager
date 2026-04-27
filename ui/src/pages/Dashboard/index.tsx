import { useEffect, useMemo, useState } from "react";
import { getIncidents, getTimings } from "../../services /incidents";
import { Incident } from "../../types/incident";

function getSeverityBadge(severity: string): "red" | "orange" | "green" {
  const normalized = severity.toUpperCase();
  if (normalized === "P0" || normalized === "P1") {
    return "red";
  }
  if (normalized === "P2") {
    return "orange";
  }
  return "green";
}

function getStateBadge(state: string): "red" | "orange" | "green" | "blue" {
  const normalized = state.toLowerCase();
  if (normalized === "resolved" || normalized === "closed") {
    return "green";
  }
  if (normalized === "investigating" || normalized === "mitigating") {
    return "orange";
  }
  if (normalized === "open") {
    return "red";
  }
  return "blue";
}

function formatStateLabel(state: string): string {
  return state.replace(/_/g, " ").replace(/\b\w/g, (ch) => ch.toUpperCase());
}

function formatTimestamp(value: string): string {
  return new Date(value).toLocaleString();
}

function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) {
    return "-";
  }

  const totalSeconds = Math.round(ms / 1000);
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const seconds = totalSeconds % 60;

  if (hours > 0) {
    return `${hours}h ${minutes}m`;
  }
  if (minutes > 0) {
    return `${minutes}m ${seconds}s`;
  }
  return `${seconds}s`;
}

type TrendMetric = {
  label: string;
  value: string;
  sampleSize: number;
};

const defaultTrendMetrics: TrendMetric[] = [
  { label: "MTTD", value: "-", sampleSize: 0 },
  { label: "MTTA", value: "-", sampleSize: 0 },
  { label: "MTTM", value: "-", sampleSize: 0 },
  { label: "MTTR", value: "-", sampleSize: 0 },
];

const metricKeyMap: Record<string, string> = {
  mttd: "MTTD",
  mtta: "MTTA",
  mttm: "MTTM",
  mttr: "MTTR",
};

export default function Dashboard() {
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [severity, setSeverity] = useState("all");
  const [state, setState] = useState("all");
  const [trendMetrics, setTrendMetrics] = useState<TrendMetric[]>(defaultTrendMetrics);

  useEffect(() => {
    async function fetchIncidents() {
      setLoading(true);
      setError(null);
      try {
        const data = await getIncidents({
          severity: severity === "all" ? undefined : severity,
          state: state === "all" ? undefined : state,
        });
        setIncidents(data);
      } catch {
        setError("Failed to load incidents from IM-core.");
      } finally {
        setLoading(false);
      }
    }

    fetchIncidents();
  }, [severity, state]);

  useEffect(() => {
    async function fetchTimingMetrics() {
      if (incidents.length === 0) {
        setTrendMetrics(defaultTrendMetrics);
        return;
      }

      const accumulator: Record<string, number[]> = {
        MTTD: [],
        MTTA: [],
        MTTM: [],
        MTTR: [],
      };

      const timingResults = await Promise.allSettled(
        incidents.slice(0, 25).map(async (incident) => {
          const timings = await getTimings(incident.id);
          const createdAtMs = new Date(incident.created_at).getTime();

          timings.forEach((timing) => {
            const metricLabel = metricKeyMap[timing.key.toLowerCase()];
            if (!metricLabel) {
              return;
            }

            const recordedAtMs = new Date(timing.recorded_at).getTime();
            const delta = recordedAtMs - createdAtMs;
            if (delta > 0) {
              accumulator[metricLabel].push(delta);
            }
          });
        })
      );

      const hasAnyTimings = timingResults.some((result) => result.status === "fulfilled");
      if (!hasAnyTimings) {
        setTrendMetrics(defaultTrendMetrics);
        return;
      }

      const nextMetrics = defaultTrendMetrics.map((metric) => {
        const values = accumulator[metric.label];
        if (!values || values.length === 0) {
          return { ...metric };
        }

        const averageMs = values.reduce((sum, value) => sum + value, 0) / values.length;
        return {
          label: metric.label,
          value: formatDuration(averageMs),
          sampleSize: values.length,
        };
      });

      setTrendMetrics(nextMetrics);
    }

    fetchTimingMetrics();
  }, [incidents]);

  const visibleIncidents = useMemo(() => {
    const normalizedQuery = query.trim().toLowerCase();
    if (!normalizedQuery) {
      return incidents;
    }

    return incidents.filter(
      (incident) =>
        incident.id.toLowerCase().includes(normalizedQuery) ||
        incident.title.toLowerCase().includes(normalizedQuery)
    );
  }, [incidents, query]);

  const totalCount = incidents.length;
  const activeCount = incidents.filter((incident) => {
    const normalized = incident.state.toLowerCase();
    return normalized !== "resolved" && normalized !== "closed";
  }).length;
  const investigatingCount = incidents.filter(
    (incident) => incident.state.toLowerCase() === "investigating"
  ).length;
  const resolvedCount = incidents.filter((incident) => {
    const normalized = incident.state.toLowerCase();
    return normalized === "resolved" || normalized === "closed";
  }).length;

  return (
    <div className="page-content">
      <div className="card-grid five">
        <div className="stat-card blue">
          <h3>Total Incidents</h3>
          <div className="stat-value">{totalCount}</div>
        </div>
        <div className="stat-card red">
          <h3>Active</h3>
          <div className="stat-value">{activeCount}</div>
        </div>
        <div className="stat-card orange">
          <h3>Investigating</h3>
          <div className="stat-value">{investigatingCount}</div>
        </div>
        <div className="stat-card purple">
          <h3>Filtered</h3>
          <div className="stat-value">{visibleIncidents.length}</div>
        </div>
        <div className="stat-card green">
          <h3>Resolved</h3>
          <div className="stat-value">{resolvedCount}</div>
        </div>
      </div>

      <div className="surface-card">
        <div className="table-header">
          <h3>Trends</h3>
          <span className="link-text">Based on incident timings</span>
        </div>
        <div className="card-grid four">
          {trendMetrics.map((metric) => (
            <div className="surface-card" key={metric.label}>
              <div className="trend-row">
                <strong>{metric.label}</strong>
                <span className="trend-delta">n={metric.sampleSize}</span>
              </div>
              <div className="trend-line" />
              <div className="trend-value">{metric.value}</div>
              <div className="muted-text">Avg {metric.label} from recorded timings</div>
            </div>
          ))}
        </div>
      </div>

      <div className="table-card">
        <div className="table-header">
          <div>
            <h3>Recent Incidents</h3>
            <div className="muted-text">{totalCount} incidents from IM-core</div>
          </div>
          <div className="table-controls">
            <input
              className="search-input"
              placeholder="Search incidents..."
              value={query}
              onChange={(event) => setQuery(event.target.value)}
            />
            <select
              className="search-input"
              value={severity}
              onChange={(event) => setSeverity(event.target.value)}
            >
              <option value="all">All Severity</option>
              <option value="P0">P0</option>
              <option value="P1">P1</option>
              <option value="P2">P2</option>
              <option value="P3">P3</option>
              <option value="P4">P4</option>
            </select>
            <select className="search-input" value={state} onChange={(event) => setState(event.target.value)}>
              <option value="all">All Status</option>
              <option value="open">Open</option>
              <option value="investigating">Investigating</option>
              <option value="mitigating">Mitigating</option>
              <option value="resolved">Resolved</option>
              <option value="closed">Closed</option>
            </select>
          </div>
        </div>
        {error ? <div className="muted-text" style={{ padding: "12px 18px" }}>{error}</div> : null}
        <table className="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Title</th>
              <th>Severity</th>
              <th>Status</th>
              <th>Started At</th>
              <th>Updated At</th>
              <th>Participants</th>
              <th>RCA</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={8}>Loading incidents...</td>
              </tr>
            ) : null}
            {!loading && visibleIncidents.length === 0 ? (
              <tr>
                <td colSpan={8}>No incidents found for selected filters.</td>
              </tr>
            ) : null}
            {!loading
              ? visibleIncidents.map((incident) => (
                  <tr key={incident.id}>
                    <td>{incident.id}</td>
                    <td>{incident.title}</td>
                    <td>
                      <span className={`badge ${getSeverityBadge(incident.severity)}`}>
                        {incident.severity.toUpperCase()}
                      </span>
                    </td>
                    <td>
                      <span className={`badge ${getStateBadge(incident.state)}`}>
                        {formatStateLabel(incident.state)}
                      </span>
                    </td>
                    <td>{formatTimestamp(incident.created_at)}</td>
                    <td>{formatTimestamp(incident.updated_at)}</td>
                    <td>{incident.participants.length}</td>
                    <td>
                      <span className={`badge ${incident.rca_approved ? "green" : "orange"}`}>
                        {incident.rca_approved ? "Approved" : "Pending"}
                      </span>
                    </td>
                  </tr>
                ))
              : null}
          </tbody>
        </table>
      </div>
    </div>
  );
}