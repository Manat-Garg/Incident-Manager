import { request } from "../client";
import { WorkflowConfig, WorkflowState, WorkflowTransition } from "../../types/workflow";
import {
  WorkflowStatesResponse,
  WorkflowTransitionsResponse,
  WorkflowTimingKeysResponse,
} from "../../types/incident";

/**
 * Raw backend workflow schema returned by GET /api/workflow.
 */
type WorkflowConfigApi = {
  name: string;
  initial_state: string;
  states: Array<{
    name: string;
    label: string;
    is_terminal?: boolean;
  }>;
  transitions: Array<{
    from: string;
    to: string;
    timing_key?: string;
  }>;
  timing_labels: Record<string, string>;
};

function mapWorkflowState(raw: WorkflowConfigApi["states"][number]): WorkflowState {
  return {
    name: raw.name,
    label: raw.label,
    isTerminal: raw.is_terminal ?? false,
  };
}

function mapWorkflowTransition(raw: WorkflowConfigApi["transitions"][number]): WorkflowTransition {
  return {
    from: raw.from,
    to: raw.to,
    timingKey: raw.timing_key,
  };
}

function mapWorkflowConfig(raw: WorkflowConfigApi): WorkflowConfig {
  return {
    name: raw.name,
    initialState: raw.initial_state,
    states: raw.states.map(mapWorkflowState),
    transitions: raw.transitions.map(mapWorkflowTransition),
    timingLabels: raw.timing_labels ?? {},
    loaded: true,
  };
}

export async function getWorkflowStates(): Promise<string[]> {
  const payload = await request<WorkflowStatesResponse>("/api/workflow/states", { method: "GET" });
  return payload.states;
}

export async function getWorkflowTransitions(): Promise<WorkflowTransitionsResponse["transitions"]> {
  const payload = await request<WorkflowTransitionsResponse>("/api/workflow/transitions", { method: "GET" });
  return payload.transitions;
}

export async function getWorkflowTimingKeys(): Promise<string[]> {
  const payload = await request<WorkflowTimingKeysResponse>("/api/workflow/timing-keys", { method: "GET" });
  return payload.timing_keys;
}

/**
 * Fetch the complete workflow config from the backend.
 * This is the single source of truth for states, transitions, and timing labels.
 */
export async function getWorkflowConfig(): Promise<WorkflowConfig> {
  const raw = await request<WorkflowConfigApi>("/api/workflow", { method: "GET" });
  return mapWorkflowConfig(raw);
}
