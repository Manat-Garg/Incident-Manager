import { formatDuration } from "../../../../utils/duration";
import { LifecycleMetric } from "../../utils/lifecycle";

type LifecycleMetricsProps = {
  metrics: LifecycleMetric[] | null;
};

const FALLBACK_METRICS: LifecycleMetric[] = [
  { label: "MTTM", valueMs: null },
  { label: "MTTS", valueMs: null },
  { label: "MTTR", valueMs: null },
  { label: "MTTC", valueMs: null },
];

export default function LifecycleMetricsDisplay({ metrics }: LifecycleMetricsProps) {
  const displayMetrics = metrics && metrics.length > 0 ? metrics : FALLBACK_METRICS;

  return (
    <div className="lifecycle-metrics-grid">
      {displayMetrics.map(({ label, valueMs }) => (
        <div key={label} className="lifecycle-metric-card">
          <span className="lifecycle-metric-label">{label}</span>
          <span className="lifecycle-metric-value">
            {valueMs !== null && valueMs >= 0 ? formatDuration(valueMs) : "—"}
          </span>
        </div>
      ))}
    </div>
  );
}
