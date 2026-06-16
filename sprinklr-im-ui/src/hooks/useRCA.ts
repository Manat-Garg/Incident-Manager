import { useCallback, useState } from "react";
import { getRCA, updateRCA, approveRCA } from "../api/endpoints/rca";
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

  const updateRCAContent = useCallback(async (content: { summary: string; description: string }) => {
    setLoading(true);
    setError(null);
    try {
      const updated = await updateRCA(incidentId, { content });
      setData(updated);
      return updated;
    } catch {
      setError("Failed to update RCA");
      return null;
    } finally {
      setLoading(false);
    }
  }, [incidentId]);

  const approveRCAAction = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const updated = await approveRCA(incidentId);
      setData(updated);
      return updated;
    } catch {
      setError("Failed to approve RCA");
      return null;
    } finally {
      setLoading(false);
    }
  }, [incidentId]);

  return { loading, data, error, fetchRCA, updateRCAContent, approveRCA: approveRCAAction };
}