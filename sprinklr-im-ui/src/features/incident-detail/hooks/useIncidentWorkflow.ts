import { useEffect, useState } from "react";
import { WorkflowConfig } from "../../../types/workflow";
import { getWorkflowConfig } from "../../../api/endpoints/workflows";

const EMPTY_CONFIG: WorkflowConfig = {
  name: "",
  initialState: "",
  states: [],
  transitions: [],
  timingLabels: {},
  loaded: false,
};

export function useIncidentWorkflow() {
  const [config, setConfig] = useState<WorkflowConfig>(EMPTY_CONFIG);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function fetchWorkflow() {
      setLoading(true);
      setError(null);
      try {
        const fetched = await getWorkflowConfig();
        if (!cancelled) {
          setConfig(fetched);
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err : new Error(String(err)));
          setConfig(EMPTY_CONFIG);
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    fetchWorkflow();
    return () => {
      cancelled = true;
    };
  }, []);

  return { config, loading };
}
