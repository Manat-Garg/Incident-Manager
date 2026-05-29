import { Timing } from "../../../../types/timeline";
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

function findTiming(timings: Timing[], key: string): string | null {
  const t = timings.find((item) => item.key === key);
  return t?.recorded_at || null;
}

/**
 * Extract lifecycle timestamps from backend Timing records.
 * Returns a map keyed by STATE NAME so lifecycle stages can
 * look up their timestamp directly.
 *
 * Rules:
 *   - Initial state → createdAt
 *   - Other states  → timing from the transition that leads TO the state
 */
export function extractLifecycleTimestamps(
  createdAt: string | undefined,
  timings: Timing[],
  config?: WorkflowConfig
): LifecycleTimestamps {
  const result: Record<string, string | null> = {};

  if (!config || config.states.length === 0) {
    return result;
  }

  // Build state → timingKey map from transitions
  const stateToTimingKey: Record<string, string> = {};
  for (const t of config.transitions) {
    if (t.timingKey) {
      stateToTimingKey[t.to] = t.timingKey;
    }
  }

  for (const state of config.states) {
    if (!state.name) continue;

    if (state.name === config.initialState) {
      result[state.name] = createdAt ?? null;
    } else {
      const timingKey = stateToTimingKey[state.name];
      if (!timingKey) {
        result[state.name] = null;
      } else {
        result[state.name] = findTiming(timings, timingKey);
      }
    }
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
