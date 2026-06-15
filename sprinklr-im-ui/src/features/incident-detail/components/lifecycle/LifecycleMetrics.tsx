import { formatDuration } from "../../../../utils/duration";
import { LifecycleMetric } from "../../utils/lifecycle";

type LifecycleMetricsProps = {
  metrics: LifecycleMetric[] | null;
  // MTTD is a manually-entered value (no calculation), rendered before MTTM.
  mttd?: string;
  isEditing?: boolean;
  onMttdChange?: (value: string) => void;
};

export default function LifecycleMetricsDisplay({
  metrics,
  mttd = "",
  isEditing = false,
  onMttdChange,
}: LifecycleMetricsProps) {
  const hasMetrics = metrics && metrics.length > 0;
  // Render even with no derived metrics, so the editable MTTD card is always shown.
  if (!hasMetrics && !isEditing && !mttd) return null;

  return (
    <div className="lifecycle-metrics-grid">
      {/* MTTD — manual, editable, always first (before MTTM). */}
      <div className="lifecycle-metric-card">
        <span className="lifecycle-metric-label">MTTD</span>
        {isEditing ? (
          <input
            className="lifecycle-mttd-input"
            type="text"
            value={mttd}
            placeholder="e.g. 15m"
            onChange={(e) => onMttdChange?.(e.target.value)}
          />
        ) : (
          <span className="lifecycle-metric-value">{mttd || "—"}</span>
        )}
      </div>

      {metrics?.map(({ label, valueMs }) => (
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
