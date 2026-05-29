export type WorkflowState = {
  name: string;
  label: string;
  isTerminal?: boolean;
};

export type WorkflowTransition = {
  from: string;
  to: string;
  timingKey?: string;
};

export type WorkflowConfig = {
  name: string;
  initialState: string;
  states: WorkflowState[];
  transitions: WorkflowTransition[];
  timingLabels: Record<string, string>;
  loaded: boolean;
};
