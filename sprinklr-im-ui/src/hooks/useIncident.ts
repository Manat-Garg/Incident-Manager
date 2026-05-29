import { useEffect, useState } from "react";
import { Incident } from "../types/incident";
import { getIncidentById } from "../api/endpoints/incidents";

export function useIncident(id: string) {
  const [data, setData] = useState<Incident | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function fetchIncident() {
      try {
        const incident = await getIncidentById(id);
        setData(incident);
      } catch {
        setError("Failed to load incident");
      } finally {
        setLoading(false);
      }
    }

    fetchIncident();
  }, [id]);

  return { data, loading, error };
}