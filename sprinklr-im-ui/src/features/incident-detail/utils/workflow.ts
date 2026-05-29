import { WorkflowConfig } from "../../../types/workflow";
import {
  LifecycleTimestamps,
  LifecycleStage,
  buildStagesFromTimestamps,
} from "./lifecycle/calculations";

export function getAllowedTransitions(
  currentState: string | undefined | null,
  config?: WorkflowConfig
): string[] {
  const safeState = String(currentState ?? "");
  if (!safeState || !config || config.transitions.length === 0) {
    return [];
  }

  return config.transitions
    .filter((t) => t.from === safeState)
    .map((t) => t.to);
}

export function statusTone(
  state: string | undefined | null,
  config?: WorkflowConfig
): "red" | "orange" | "green" | "blue" {
  const safeState = String(state ?? "");
  if (!safeState) return "blue";

  if (config && config.states.length > 0) {
    const index = config.states.findIndex((s) => s.name === safeState);
    const total = config.states.length;
    if (index >= 0 && total > 1) {
      const progress = index / (total - 1);
      if (progress <= 0.33) return "red";
      if (progress <= 0.66) return "orange";
      return "green";
    }
  }

  return "blue";
}

export function buildLifecycleStages(
  timestamps: LifecycleTimestamps,
  config?: WorkflowConfig
): LifecycleStage[] {
  if (!config || config.states.length === 0) {
    return [];
  }

  return buildStagesFromTimestamps(timestamps, config.states);
}


