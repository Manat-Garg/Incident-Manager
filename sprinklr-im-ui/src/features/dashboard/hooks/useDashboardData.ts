import { useCallback, useEffect, useState } from "react";
import { getDashboard } from "../../../api/endpoints/dashboard";
import type { DashboardResponse } from "../../../types/dashboard";

type UseDashboardDataOptions = {
  days?: number;
};

export function useDashboardData(options: UseDashboardDataOptions = {}) {
  const { days } = options;
  const [data, setData] = useState<DashboardResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetch = useCallback(async () => {
    setLoading(true);
    setError(null);

    try {
      const result = await getDashboard(days);
      setData(result);
    } catch {
      setError("Failed to load dashboard data");
      setData(null);
    } finally {
      setLoading(false);
    }
  }, [days]);

  useEffect(() => {
    fetch();
  }, [fetch]);

  return { data, loading, error, refetch: fetch };
}
