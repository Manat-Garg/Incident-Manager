import { useEffect, useState } from "react";
import { getIncidents } from "../api/endpoints/incidents";
import { Incident } from "../types/incident";

export function useIncidents() {
  const [data, setData] = useState<Incident[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function fetchIncidents() {
      try {
        const response = await getIncidents();
        setData(response.incidents);
      } catch {
        setError("Failed to load incidents");
      } finally {
        setLoading(false);
      }
    }

    fetchIncidents();
  }, []);

  return { data, loading, error };
}