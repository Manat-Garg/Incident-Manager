import { type ReactNode, useMemo, useState } from "react";
import type { DashboardMonthlyTrendPoint } from "../../../types/dashboard";

type DashboardLineChartProps = {
  title: string;
  subtitle: string;
  data?: DashboardMonthlyTrendPoint[];
  loading: boolean;
  headerControl?: ReactNode;
  summaryLabel?: string;
  tooltipSingular: string;
  tooltipPlural: string;
};

const CHART_WIDTH = 640;
const CHART_HEIGHT = 220;
const MARGIN = { top: 18, right: 22, bottom: 38, left: 42 };

export default function DashboardLineChart({
  title,
  subtitle,
  data,
  loading,
  headerControl,
  summaryLabel,
  tooltipSingular,
  tooltipPlural,
}: DashboardLineChartProps) {
  const [activeIndex, setActiveIndex] = useState<number | null>(null);
  const points = data ?? [];
  const hasData = points.length > 0;
  const summaryValue = points.reduce((total, point) => total + point.count, 0);

  const chart = useMemo(() => {
    const innerWidth = CHART_WIDTH - MARGIN.left - MARGIN.right;
    const innerHeight = CHART_HEIGHT - MARGIN.top - MARGIN.bottom;
    const maxCount = Math.max(...points.map((point) => point.count), 0);
    const yMax = Math.max(4, Math.ceil(maxCount));
    const tickCount = Math.min(4, yMax);
    const ticks = Array.from({ length: tickCount + 1 }, (_, i) => Math.round((yMax / tickCount) * i));

    const coordinates = points.map((point, index) => {
      const x = MARGIN.left + (points.length === 1 ? innerWidth / 2 : (innerWidth / (points.length - 1)) * index);
      const y = MARGIN.top + innerHeight - (point.count / yMax) * innerHeight;
      return { ...point, x, y };
    });

    const linePath = coordinates
      .map((point, index) => `${index === 0 ? "M" : "L"} ${point.x} ${point.y}`)
      .join(" ");

    return { coordinates, innerHeight, linePath, ticks, yMax };
  }, [points]);

  const activePoint = activeIndex == null ? null : chart.coordinates[activeIndex];
  const tooltipPosition = activePoint
    ? {
        left: Math.min(84, Math.max(16, (activePoint.x / CHART_WIDTH) * 100)),
        top: (activePoint.y / CHART_HEIGHT) * 100,
        placement: activePoint.y < 64 ? "below" : "above",
      }
    : null;

  return (
    <div className="metric-card dashboard-trend-card">
      <div className="dashboard-trend-header">
        <div>
          <h3>{title}</h3>
          <div className="muted-text">{subtitle}</div>
        </div>
        {headerControl}
      </div>

      {!loading && hasData && summaryLabel ? (
        <div className="dashboard-trend-summary">
          <div className="dashboard-trend-summary-value">{summaryValue.toLocaleString()}</div>
          <div className="dashboard-trend-summary-label">{summaryLabel}</div>
        </div>
      ) : null}

      {loading ? (
        <div className="dashboard-chart-loading" aria-label={`${title} loading`}>
          <span className="skeleton-line" style={{ width: "90%", height: 150 }} />
          <span className="skeleton-line" style={{ width: "70%" }} />
        </div>
      ) : !hasData ? (
        <div className="dashboard-chart-empty muted-text">No trend data available</div>
      ) : (
        <div className="dashboard-chart-wrap">
          <svg
            className="dashboard-line-chart"
            viewBox={`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`}
            role="img"
            aria-label={`${title} line chart`}
          >
            {chart.ticks.map((tick) => {
              const y = MARGIN.top + chart.innerHeight - (tick / chart.yMax) * chart.innerHeight;
              return (
                <g key={tick}>
                  <line
                    className="dashboard-chart-grid-line"
                    x1={MARGIN.left}
                    x2={CHART_WIDTH - MARGIN.right}
                    y1={y}
                    y2={y}
                  />
                  <text className="dashboard-chart-y-label" x={MARGIN.left - 12} y={y + 4} textAnchor="end">
                    {tick}
                  </text>
                </g>
              );
            })}

            <line
              className="dashboard-chart-axis"
              x1={MARGIN.left}
              x2={CHART_WIDTH - MARGIN.right}
              y1={CHART_HEIGHT - MARGIN.bottom}
              y2={CHART_HEIGHT - MARGIN.bottom}
            />
            <line
              className="dashboard-chart-axis"
              x1={MARGIN.left}
              x2={MARGIN.left}
              y1={MARGIN.top}
              y2={CHART_HEIGHT - MARGIN.bottom}
            />

            <path className="dashboard-chart-line" d={chart.linePath} />

            {chart.coordinates.map((point, index) => (
              <g key={`${point.month}-${index}`}>
                <text className="dashboard-chart-x-label" x={point.x} y={CHART_HEIGHT - 12} textAnchor="middle">
                  {point.month}
                </text>
                <circle
                  className="dashboard-chart-hit-target"
                  cx={point.x}
                  cy={point.y}
                  r="14"
                  tabIndex={0}
                  onMouseEnter={() => setActiveIndex(index)}
                  onMouseLeave={() => setActiveIndex(null)}
                  onFocus={() => setActiveIndex(index)}
                  onBlur={() => setActiveIndex(null)}
                />
                <circle
                  className={`dashboard-chart-point${activeIndex === index ? " active" : ""}`}
                  cx={point.x}
                  cy={point.y}
                  r="4"
                />
              </g>
            ))}
          </svg>

          {activePoint && tooltipPosition ? (
            <div
              className={`dashboard-chart-tooltip ${tooltipPosition.placement}`}
              style={{
                left: `${tooltipPosition.left}%`,
                top: `${tooltipPosition.top}%`,
              }}
            >
              <strong>{formatTooltipMonth(activePoint.month, activeIndex ?? 0, points.length)}</strong>
              <span>
                {activePoint.count.toLocaleString()}{" "}
                {activePoint.count === 1 ? tooltipSingular : tooltipPlural}
              </span>
            </div>
          ) : null}
        </div>
      )}
    </div>
  );
}

const MONTH_LABELS = new Map([
  ["jan", "January"],
  ["feb", "February"],
  ["mar", "March"],
  ["apr", "April"],
  ["may", "May"],
  ["jun", "June"],
  ["jul", "July"],
  ["aug", "August"],
  ["sep", "September"],
  ["oct", "October"],
  ["nov", "November"],
  ["dec", "December"],
]);

function formatTooltipMonth(month: string, index: number, totalPoints: number) {
  const fullMonth = MONTH_LABELS.get(month.trim().slice(0, 3).toLowerCase()) ?? month;
  if (totalPoints <= 0) return fullMonth;

  const now = new Date();
  const start = new Date(now.getFullYear(), now.getMonth() - (totalPoints - 1), 1);
  const pointDate = new Date(start.getFullYear(), start.getMonth() + index, 1);

  return `${fullMonth} ${pointDate.getFullYear()}`;
}
