import { formatDuration } from "../../../../utils/duration";
import { LifecycleMetric } from "../../utils/lifecycle";

type LifecycleMetricsProps = {
  metrics: LifecycleMetric[] | null;
};

export default function LifecycleMetricsDisplay({ metrics }: LifecycleMetricsProps) {
  if (!metrics || metrics.length === 0) return null;

  return (
    <div className="lifecycle-metrics-grid">
      {metrics.map(({ label, valueMs }) => (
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
