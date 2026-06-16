import { formatDuration } from "../../../../utils/duration";
import { LifecycleMetric } from "../../utils/lifecycle";

type LifecycleMetricsProps = {
  metrics: LifecycleMetric[] | null;
  // MTTD is a manually-entered value (no calculation), rendered before MTTM.
  mttd?: string;
  isEditing?: boolean;
  onMttdChange?: (value: string) => void;
};

// The metrics we show, in order, each with a definition rendered (faded) under
// the value at all times. MTTS is intentionally excluded.
const MTTD_LABEL = "MTTD";

const METRIC_DEFS: Array<{ abbr: string; definition: string }> = [
  { abbr: MTTD_LABEL, definition: "Mean Time To Detect" },
  { abbr: "MTTM", definition: "Mean Time To Mitigate" },
  { abbr: "MTTMo", definition: "Mean Time To Monitoring" },
  { abbr: "MTTR", definition: "Mean Time To Resolve" },
  { abbr: "MTTC", definition: "Mean Time To Close" },
];

export default function LifecycleMetricsDisplay({
  metrics,
  mttd = "",
  isEditing = false,
  onMttdChange,
}: LifecycleMetricsProps) {
  // Look up computed durations by their abbreviation label (MTTM/MTTR/MTTC…).
  const valueByLabel = new Map<string, number | null>();
  for (const m of metrics ?? []) {
    valueByLabel.set(m.label, m.valueMs);
  }

  return (
    <div className="lifecycle-metrics-grid">
      {METRIC_DEFS.map(({ abbr, definition }) => {
        const valueMs = valueByLabel.get(abbr);
        const isMttd = abbr === MTTD_LABEL;
        return (
          <div key={abbr} className="lifecycle-metric-card">
            <div className="lifecycle-metric-line">
              <span className="lifecycle-metric-label">{abbr}</span>
              {isMttd ? (
                isEditing ? (
                  <input
                    className="lifecycle-mttd-input"
                    type="text"
                    value={mttd}
                    placeholder="e.g. 15m"
                    onChange={(e) => onMttdChange?.(e.target.value)}
                  />
                ) : (
                  <span className="lifecycle-metric-value">{mttd || "—"}</span>
                )
              ) : (
                <span className="lifecycle-metric-value">
                  {valueMs !== undefined && valueMs !== null && valueMs >= 0
                    ? formatDuration(valueMs)
                    : "—"}
                </span>
              )}
            </div>
            {/* Definition always shown, faded. */}
            <span className="lifecycle-metric-definition">{definition}</span>
          </div>
        );
      })}
    </div>
  );
}
