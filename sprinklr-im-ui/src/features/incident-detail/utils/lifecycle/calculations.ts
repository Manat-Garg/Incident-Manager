import { StateTimingRecord } from "../../../../types/timeline";
import { WorkflowConfig, WorkflowState } from "../../../../types/workflow";

export type LifecycleTimestamps = Record<string, string | null>;

export type LifecycleStage = {
  key: string;
  label: string;
  timestamp: string | null;
};

export type LifecycleMetric = {
  label: string;
  valueMs: number | null;
};

/**
 * Extract lifecycle timestamps from backend Timing records or StateTimingRecords.
 * Returns a map keyed by STATE NAME so lifecycle stages can
 * look up their timestamp directly.
 *
 * Priority:
 * 1. StateTimingRecord[] (new backend shape) — use entered_at directly
 * 2. Timing[] from /timings endpoint (legacy) — map via timingKey
 *
 * Rules:
 *   - Initial state → createdAt (if no state timing record exists)
 *   - Other states  → timing from the transition that leads TO the state
 */
export function extractLifecycleTimestamps(
  createdAt: string | undefined,
  config?: WorkflowConfig,
  stateTimingRecords?: StateTimingRecord[]
): LifecycleTimestamps {
  const result: Record<string, string | null> = {};

  if (!config || config.states.length === 0) {
    return result;
  }

  if (stateTimingRecords && stateTimingRecords.length > 0) {
    const timingMap: Record<string, string> = {};
    for (const record of stateTimingRecords) {
      timingMap[record.state] = record.entered_at;
    }

    for (const state of config.states) {
      if (!state.name) continue;
      result[state.name] = timingMap[state.name] ?? null;
    }

    if (!result[config.initialState] && createdAt) {
      result[config.initialState] = createdAt;
    }

    return result;
  }

  for (const state of config.states) {
    if (!state.name) continue;
    result[state.name] = null;
  }

  if (!result[config.initialState] && createdAt) {
    result[config.initialState] = createdAt;
  }

  return result;
}

/**
 * Build lifecycle stages from backend workflow states.
 */
export function buildStagesFromTimestamps(
  timestamps: LifecycleTimestamps,
  states: WorkflowState[]
): LifecycleStage[] {
  return states.map((state) => ({
    key: state.name,
    label: state.label,
    timestamp: timestamps[state.name] ?? null,
  }));
}

/**
 * Compute lifecycle metrics from consecutive workflow states.
 * Each metric represents the duration between two consecutive states.
 */
export function computeLifecycleMetrics(
  timestamps: LifecycleTimestamps,
  config?: WorkflowConfig
): LifecycleMetric[] {
  if (!config || config.states.length === 0) {
    return [];
  }

  const metrics: LifecycleMetric[] = [];

  for (let i = 0; i < config.states.length - 1; i++) {
    const fromState = config.states[i];
    const toState = config.states[i + 1];

    const from = timestamps[fromState.name];
    const to = timestamps[toState.name];

    let valueMs: number | null = null;
    if (from && to) {
      valueMs = new Date(to).getTime() - new Date(from).getTime();
      if (valueMs < 0) valueMs = null;
    }

    const transition = config.transitions.find(
      (t) => t.from === fromState.name && t.to === toState.name
    );

    const label = transition?.timingKey
      ? (config.timingLabels[transition.timingKey] ?? transition.timingKey.toUpperCase())
      : `${fromState.label} → ${toState.label}`;

    metrics.push({ label, valueMs });
  }

  return metrics;
}

/**
 * Given a state name and workflow config, return the timing key
 * that should be used when recording a timestamp for that state.
 */
export function getTimingKeyForState(
  stateName: string,
  config?: WorkflowConfig
): string {
  if (!config) return stateName;

  if (stateName === config.initialState) {
    return stateName;
  }

  const transition = config.transitions.find(
    (t) => t.to === stateName && t.timingKey
  );

  return transition?.timingKey ?? stateName;
}
