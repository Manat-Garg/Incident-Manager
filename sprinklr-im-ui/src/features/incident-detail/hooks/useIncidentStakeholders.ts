import { useState, useCallback, useRef, useEffect } from "react";
import {
  addStakeholders as apiAddStakeholders,
  removeStakeholder as apiRemoveStakeholder,
  listStakeholders,
  type Stakeholder,
} from "../../../api/endpoints/stakeholders";
import type { PeoplePickerUser } from "../../../types/peoplePicker";

export function useIncidentStakeholders(
  incidentId: string | undefined,
  onError?: (message: string) => void
) {
  const [stakeholders, setStakeholders] = useState<Stakeholder[]>([]);
  const [loading, setLoading] = useState(false);
  const stakeholdersRef = useRef(stakeholders);
  const onErrorRef = useRef(onError);
  stakeholdersRef.current = stakeholders;
  onErrorRef.current = onError;

  const fetchStakeholders = useCallback(async () => {
    if (!incidentId) return;
    setLoading(true);
    try {
      const data = await listStakeholders(incidentId);
      setStakeholders(data);
    } catch (err) {
      console.error("Failed to load stakeholders:", err);
      onErrorRef.current?.("Failed to load stakeholders.");
    } finally {
      setLoading(false);
    }
  }, [incidentId]);

  const addStakeholders = useCallback(
    async (users: PeoplePickerUser[]) => {
      if (!incidentId || users.length === 0) return;

      const currentStakeholders = stakeholdersRef.current;
      const previous = [...currentStakeholders];
      const existingIds = new Set(currentStakeholders.map((s) => s.id));

      const newUsers = users.filter((u) => !existingIds.has(u.id));
      if (newUsers.length === 0) return;

      const optimisticEntries: Stakeholder[] = newUsers.map((u) => ({
        id: u.id,
        displayName: u.displayName,
        email: u.email,
        addedBy: "",
        addedAt: new Date().toISOString(),
      }));

      setStakeholders((prev) => [...prev, ...optimisticEntries]);

      try {
        const response = await apiAddStakeholders(incidentId, {
          users: newUsers.map((u) => ({
            userId: u.id,
            displayName: u.displayName,
            email: u.email,
          })),
        });
        setStakeholders((prev) => {
          const prevIds = new Set(prev.map((s) => s.id));
          const merged = [...prev];
          for (const sh of response.stakeholders) {
            if (!prevIds.has(sh.id)) {
              merged.push(sh);
            }
          }
          return merged;
        });
      } catch (err) {
        console.error("Failed to add stakeholders:", err);
        setStakeholders(previous);
        onErrorRef.current?.("Failed to add stakeholders.");
      }
    },
    [incidentId]
  );

  const removeStakeholder = useCallback(
    async (userId: string) => {
      if (!incidentId) return;

      const previous = [...stakeholdersRef.current];
      setStakeholders((prev) => prev.filter((s) => s.id !== userId));

      try {
        await apiRemoveStakeholder(incidentId, userId);
      } catch (err) {
        console.error("Failed to remove stakeholder:", err);
        setStakeholders(previous);
        onErrorRef.current?.("Failed to remove stakeholder.");
      }
    },
    [incidentId]
  );

  useEffect(() => {
    if (incidentId) {
      fetchStakeholders();
    }
  }, [incidentId, fetchStakeholders]);

  return {
    stakeholders,
    stakeholdersLoading: loading,
    addStakeholders,
    removeStakeholder,
  };
}
