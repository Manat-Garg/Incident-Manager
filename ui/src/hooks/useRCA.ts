import { useCallback, useState } from "react";
import { getRCA, updateOrApproveRCA } from "../services /incidents";
import { RCA } from "../types/rca";

export function useRCA(incidentId: string) {
  const [loading, setLoading] = useState(false);
  const [data, setData] = useState<RCA | null>(null);
  const [error, setError] = useState<string | null>(null);

  const fetchRCA = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const rca = await getRCA(incidentId);
      setData(rca);
      return rca;
    } catch {
      setError("Failed to fetch RCA");
      return null;
    } finally {
      setLoading(false);
    }
  }, [incidentId]);

  const approveRCA = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const updated = await updateOrApproveRCA(incidentId, { approved: true });
      setData(updated);
      return updated;
    } catch {
      setError("Failed to approve RCA");
      return null;
    } finally {
      setLoading(false);
    }
  }, [incidentId]);

  return { loading, data, error, fetchRCA, approveRCA };
}