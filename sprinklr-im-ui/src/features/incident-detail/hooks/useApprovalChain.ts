import { useState, useCallback, useEffect, useRef } from "react";
import {
  getApprovalChain,
  addApprovalLevel,
  removeApprovalLevel,
  addLevelOwners,
  removeChainOwner,
  approveLevel as apiApproveLevel,
  type ApprovalChain,
} from "../../../api/endpoints/approvalChain";
import type { PeoplePickerUser } from "../../../types/peoplePicker";

const EMPTY_CHAIN: ApprovalChain = {
  levels: [],
  pendingLevel: 0,
  highestLevel: 0,
  highestApproved: false,
  incidentClosed: false,
  editedPending: false,
};

export function useApprovalChain(
  incidentId: string | undefined,
  onError?: (message: string) => void,
) {
  const [chain, setChain] = useState<ApprovalChain>(EMPTY_CHAIN);
  const [loading, setLoading] = useState(false);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  const fetchChain = useCallback(async (): Promise<ApprovalChain | undefined> => {
    if (!incidentId) return undefined;
    setLoading(true);
    try {
      const data = await getApprovalChain(incidentId);
      const next = data ?? EMPTY_CHAIN;
      setChain(next);
      return next;
    } catch (err) {
      console.error("Failed to load approval chain:", err);
      onErrorRef.current?.("Failed to load approval levels.");
      return undefined;
    } finally {
      setLoading(false);
    }
  }, [incidentId]);

  useEffect(() => {
    if (incidentId) fetchChain();
  }, [incidentId, fetchChain]);

  const addLevel = useCallback(async () => {
    if (!incidentId) return;
    try {
      await addApprovalLevel(incidentId);
      await fetchChain();
    } catch (err) {
      console.error("Failed to add level:", err);
      onErrorRef.current?.("Failed to add level.");
    }
  }, [incidentId, fetchChain]);

  const removeLevel = useCallback(
    async (level: number) => {
      if (!incidentId) return;
      try {
        await removeApprovalLevel(incidentId, level);
        await fetchChain();
      } catch (err) {
        console.error("Failed to remove level:", err);
        onErrorRef.current?.((err as Error)?.message || "Failed to remove level.");
      }
    },
    [incidentId, fetchChain],
  );

  const addOwners = useCallback(
    async (level: number, users: PeoplePickerUser[]) => {
      if (!incidentId || users.length === 0) return;
      try {
        await addLevelOwners(
          incidentId,
          level,
          users.map((u) => ({ userId: u.id, displayName: u.displayName, email: u.email })),
        );
        await fetchChain();
      } catch (err) {
        console.error("Failed to add owners:", err);
        onErrorRef.current?.((err as Error)?.message || "Failed to add owners.");
      }
    },
    [incidentId, fetchChain],
  );

  const removeOwner = useCallback(
    async (userId: string) => {
      if (!incidentId) return;
      try {
        await removeChainOwner(incidentId, userId);
        await fetchChain();
      } catch (err) {
        console.error("Failed to remove owner:", err);
        onErrorRef.current?.("Failed to remove owner.");
      }
    },
    [incidentId, fetchChain],
  );

  const approveLevel = useCallback(
    async (level: number): Promise<ApprovalChain | undefined> => {
      if (!incidentId) return undefined;
      const res = await apiApproveLevel(incidentId, level);
      if (res?.chain) {
        setChain(res.chain);
        return res.chain;
      }
      return fetchChain();
    },
    [incidentId, fetchChain],
  );

  return {
    chain,
    chainLoading: loading,
    refetchChain: fetchChain,
    addLevel,
    removeLevel,
    addOwners,
    removeOwner,
    approveLevel,
  };
}
