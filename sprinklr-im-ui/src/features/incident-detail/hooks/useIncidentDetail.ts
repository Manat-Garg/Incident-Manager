import { useEffect, useState, useCallback, useMemo } from "react";
import { getIncidentById } from "../../../api/endpoints/incidents";
import { addParticipants, listParticipants } from "../../../api/endpoints/participants";
import { addTimelineEntry, getTimeline } from "../../../api/endpoints/timeline";
import { getStateTimings, upsertStateTiming } from "../../../api/endpoints/timings";
import { approveRCA, getRCA } from "../../../api/endpoints/rca";
import { listAttachments } from "../../../api/endpoints/attachments";
import { createNote } from "../../../api/endpoints/notes";
import { getIncidentSummary } from "../../../api/endpoints/summary";
import { createActionItem, listActionItems, updateActionItem } from "../../../api/endpoints/actionItems";
import {
  updateIncident,
  updateIncidentStatus,
} from "../../../api/incidents";
import {
  createBridge,
  addBridgeParticipants,
  addBridgeGroups,
  getIncidentBridges,
} from "../../../api/endpoints/bridges";
import {
  Incident,
  IncidentDetailApi,
  IncidentSeverity,
  IncidentParticipantRef,
  ImportantUrlRecord,
} from "../../../types/incident";
import type { StateTimingRecord } from "../../../types/timeline";
import { Bridge, ParticipantResult } from "../../../types/bridge";
import type { PeoplePickerUser } from "../../../types/peoplePicker";
import { Participant } from "../../../types/participant";
import { TimelineEntry } from "../../../types/timeline";
import type { Note } from "../../../types/note";
import type { ActionItem } from "../../../types/actionItem";
import { mapIncidentDetailApiToIncident } from "../../incidents/mappers/apiToView";
import { normalizeImportantUrls, NormalizedImportantUrl } from "../../../utils/normalize";
import {
  extractLifecycleTimestamps,
  computeLifecycleMetrics,
} from "../utils/lifecycle";
import { WorkflowConfig } from "../../../types/workflow";

export type OperationalMetadata = {
  assignee: string;
  assigneeEmail: string;
  service: string;
  team: string;
  impactSummary: string;
  functionalSolutions: string[];
  causes: string[];
  components: string[];
  regions: string[];
  customers: string[];
  impactedEnvironments: string[];
  sourceOfRequests: string[];
  impacts: string[];
  classifications: string[];
  mttd: string;
};

const initialMetadata: OperationalMetadata = {
  assignee: "",
  assigneeEmail: "",
  service: "",
  team: "",
  impactSummary: "",
  functionalSolutions: [],
  causes: [],
  components: [],
  regions: [],
  customers: [],
  impactedEnvironments: [],
  sourceOfRequests: [],
  impacts: [],
  classifications: [],
  mttd: "",
};

const INTEGRATION_POLL_INTERVAL_MS = 3000;

function hasPendingIntegrationJobs(incident: Incident | null): boolean {
  return (incident?.integrationJobs ?? []).some((job) => job.status === "pending" || job.status === "running");
}

function buildIncidentPatch(
  current: Incident,
  patch: Partial<Incident>
): Record<string, unknown> | null {
  const payload: Record<string, unknown> = {};

  const scalarFields: Array<keyof Incident> = ["title", "description", "severity"];
  for (const key of scalarFields) {
    if (patch[key] !== undefined && patch[key] !== current[key]) {
      payload[key] = patch[key];
    }
  }

  if (patch.importantUrls !== undefined) {
    const currentUrlStrings = (current.importantUrls ?? []).map((u) => u.url);
    const newItems = Array.isArray(patch.importantUrls)
      ? patch.importantUrls.map((u) => {
        if (typeof u === "string") return { url: u, title: "" };
        return { url: u.url, title: u.title || "" };
      })
      : [];
    const newUrlStrings = newItems.map((u) => u.url);
    if (JSON.stringify(currentUrlStrings) !== JSON.stringify(newUrlStrings)) {
      payload.important_urls = newItems;
    }
  }

  return Object.keys(payload).length > 0 ? payload : null;
}

function mergeApiResponse(current: Incident | null, raw: unknown): Incident | null {
  if (!current) return null;
  const api = raw as Record<string, unknown>;

  const next: Partial<Incident> = {};

  if (typeof api.id === "string") next.id = api.id;
  if (typeof api.title === "string") next.title = api.title;
  if (typeof api.description === "string") next.description = api.description;
  if (typeof api.severity === "string") next.severity = api.severity as IncidentSeverity;
  if (typeof api.current_state === "string") next.state = api.current_state;
  if (typeof api.state === "string") next.state = api.state;
  if (typeof api.rca_approved === "boolean") next.rca_approved = api.rca_approved;
  if (typeof api.created_at === "string") next.created_at = api.created_at;
  if (typeof api.updated_at === "string") next.updated_at = api.updated_at;
  if (typeof api.bridgeUrl === "string") next.bridgeUrl = api.bridgeUrl;

  const records = api.important_urls as ImportantUrlRecord[] | undefined;
  const metaUrls = (api.metadata as Record<string, unknown> | undefined)?.important_urls as string[] | undefined;
  if (records || metaUrls || Array.isArray(api.importantUrls)) {
    next.importantUrls = normalizeImportantUrls(records, undefined, metaUrls ?? (api.importantUrls as string[] | undefined));
  }
  if (Array.isArray(api.important_urls)) next.importantUrlRecords = api.important_urls as ImportantUrlRecord[];
  if (Array.isArray(api.state_timing_records)) next.stateTimingRecords = api.state_timing_records as StateTimingRecord[];
  if (Array.isArray(api.notes)) next.notes = api.notes as Note[];
  if (Array.isArray(api.integration_jobs)) next.integrationJobs = api.integration_jobs as Incident["integrationJobs"];

  if (typeof api.jiraUrl === "string") next.jiraUrl = api.jiraUrl;
  if (Array.isArray(api.participants)) next.participants = api.participants as IncidentParticipantRef[];
  if (typeof api.display_id === "string") next.displayId = api.display_id;
  if (typeof api.service === "string") next.service = api.service;
  if (typeof api.team === "string") next.team = api.team;

  return { ...current, ...next };
}

function buildMetadataPatch(
  current: OperationalMetadata,
  patch: Partial<OperationalMetadata>
): Record<string, unknown> | null {
  const payload: Record<string, unknown> = {};
  const meta: Record<string, unknown> = {};

  const metaStringMap: Record<string, string> = {
    assignee: "assignee",
    assigneeEmail: "assignee_email",
    mttd: "mttd",
    impactSummary: "additional_notes",
  };

  const metaArrayMap: Record<string, string> = {
    functionalSolutions: "functional_solutions",
    causes: "causes",
    components: "components",
    regions: "regions",
    customers: "customers",
    impactedEnvironments: "impacted_environments",
    sourceOfRequests: "source_of_requests",
    impacts: "impacts",
    classifications: "classifications",
  };

  for (const [frontendKey, backendKey] of Object.entries(metaStringMap)) {
    const newVal = (patch as Record<string, unknown>)[frontendKey];
    if (newVal !== undefined && newVal !== (current as Record<string, unknown>)[frontendKey]) {
      meta[backendKey] = newVal;
    }
  }

  for (const [frontendKey, backendKey] of Object.entries(metaArrayMap)) {
    const newVal = (patch as Record<string, unknown>)[frontendKey];
    if (newVal !== undefined) {
      const oldVal = (current as Record<string, unknown>)[frontendKey];
      if (JSON.stringify(newVal) !== JSON.stringify(oldVal)) {
        meta[backendKey] = newVal;
      }
    }
  }

  if (patch.service !== undefined && patch.service !== current.service) {
    payload.service = patch.service;
  }
  if (patch.team !== undefined && patch.team !== current.team) {
    payload.team = patch.team;
  }

  if (Object.keys(meta).length > 0) {
    payload.metadata = meta;
  }

  return Object.keys(payload).length > 0 ? payload : null;
}

export function useIncidentDetail(
  incidentId: string | undefined,
  workflowConfig?: WorkflowConfig,
  onError?: (message: string) => void
) {
  const [incident, setIncident] = useState<Incident | null>(null);
  const [participants, setParticipants] = useState<Participant[]>([]);
  const [bridges, setBridges] = useState<Bridge[]>([]);
  const [timelineEntries, setTimelineEntries] = useState<TimelineEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [bridgeLoading, setBridgeLoading] = useState(false);
  const [participantName, setParticipantName] = useState("");
  const [timelineTitle, setTimelineTitle] = useState("");
  const [timelineDescription, setTimelineDescription] = useState("");
  const [isRcaApproved, setIsRcaApproved] = useState<boolean | null>(null);
  const [rcaApprovedBy, setRcaApprovedBy] = useState<string | null>(null);
  const [rcaApprovedAt, setRcaApprovedAt] = useState<string | null>(null);
  const [showCloseCsoModal, setShowCloseCsoModal] = useState(false);
  const [metadata, setMetadata] = useState<OperationalMetadata>(initialMetadata);
  const [attachmentsLoading, setAttachmentsLoading] = useState(true);
  const [summary, setSummary] = useState<Record<string, unknown> | null>(null);
  const [summaryStatus, setSummaryStatus] = useState<string>("pending");
  const [summaryVersion, setSummaryVersion] = useState<number | null>(null);
  const [summaryLoading, setSummaryLoading] = useState(false);
  const [summaryUpdatedAt, setSummaryUpdatedAt] = useState<string | null>(null);
  const [actionItems, setActionItems] = useState<ActionItem[]>([]);

  const activeIncidentId = incident?.id ?? incidentId ?? "";

  const lifecycleTimestamps = useMemo(() => {
    if (!incident) return null;
    return extractLifecycleTimestamps(incident.created_at, workflowConfig, incident.stateTimingRecords);
  }, [incident, workflowConfig]);

  const derivedMetrics = useMemo(() => {
    if (!lifecycleTimestamps) return null;
    return computeLifecycleMetrics(lifecycleTimestamps, workflowConfig);
  }, [lifecycleTimestamps, workflowConfig]);

  const fetchIncident = useCallback(async () => {
    setLoading(true);
    setIncident(null);
    setParticipants([]);
    setBridges([]);
    setTimelineEntries([]);
    setMetadata(initialMetadata);
    setIsRcaApproved(null);
    setRcaApprovedBy(null);
    setRcaApprovedAt(null);
    setAttachmentsLoading(true);
    setActionItems([]);

    try {
      if (!incidentId) {
        setLoading(false);
        return;
      }

      const incidentData = await getIncidentById(incidentId);
      const api = incidentData as IncidentDetailApi;
      const mapped = mapIncidentDetailApiToIncident(api);
      setIncident(mapped);
      setIsRcaApproved(mapped.rca_approved ?? false);
      setMetadata(extractMetadata(api));

      // Load the RCA approver (display name preferred) for the overview card.
      getRCA(incidentId)
        .then((rca) => {
          setRcaApprovedBy(rca.approved_by_name || rca.approved_by || null);
          setRcaApprovedAt(rca.approved_at ?? null);
        })
        .catch(() => {
          /* RCA may not exist yet — leave approver empty */
        });

      const bridgesFromApi = extractBridges(api);
      try {
        const bridgesResponse = await getIncidentBridges(mapped.id);
        if (bridgesResponse.bridges && bridgesResponse.bridges.length > 0) {
          const normalizedBridges = bridgesResponse.bridges.map(normalizeBridgeFromApi);
          setBridges(normalizedBridges);
        } else {
          setBridges(bridgesFromApi);
        }
      } catch {
        setBridges(bridgesFromApi);
      }

      await Promise.allSettled([
        (async () => {
          try {
            const nextParticipants = await listParticipants(mapped.id);
            setParticipants(nextParticipants);
          } catch (err) {
            console.error("Failed to load participants:", err);
          }
        })(),
        (async () => {
          try {
            const nextTimeline = await getTimeline(mapped.id);
            setTimelineEntries(nextTimeline);
          } catch (err) {
            console.error("Failed to load timeline:", err);
          }
        })(),
        (async () => {
          try {
            const nextAttachments = await listAttachments(mapped.id);
            setIncident((prev) => prev ? { ...prev, attachments: nextAttachments } : prev);
          } catch (err) {
            console.error("Failed to load attachments:", err);
          } finally {
            setAttachmentsLoading(false);
          }
        })(),
        (async () => {
          try {
            const items = await listActionItems(mapped.id);
            setActionItems(items);
          } catch (err) {
            console.error("Failed to load action items:", err);
          }
        })(),
      ]);
    } catch (err) {
      console.error("Failed to load incident detail:", err);
    } finally {
      setLoading(false);
    }
  }, [incidentId]);

  useEffect(() => {
    fetchIncident();
  }, [fetchIncident]);

  const refreshIncidentSnapshot = useCallback(async () => {
    if (!incidentId) return;

    const incidentData = await getIncidentById(incidentId);
    const api = incidentData as IncidentDetailApi;
    const mapped = mapIncidentDetailApiToIncident(api);

    setIncident((prev) => {
      if (!prev) return mapped;
      return {
        ...prev,
        ...mapped,
        attachments: prev.attachments?.length ? prev.attachments : mapped.attachments,
        notes: mapped.notes ?? prev.notes,
      };
    });
    setIsRcaApproved(mapped.rca_approved ?? false);
    setMetadata(extractMetadata(api));

    const bridgesFromApi = extractBridges(api);
    try {
      const bridgesResponse = await getIncidentBridges(mapped.id);
      if (bridgesResponse.bridges && bridgesResponse.bridges.length > 0) {
        const normalizedBridges = bridgesResponse.bridges.map(normalizeBridgeFromApi);
        setBridges(normalizedBridges);
      } else {
        setBridges(bridgesFromApi);
      }
    } catch {
      setBridges(bridgesFromApi);
    }
  }, [incidentId]);

  useEffect(() => {
    if (!hasPendingIntegrationJobs(incident)) return;

    const timer = window.setInterval(() => {
      refreshIncidentSnapshot().catch((err) => {
        console.error("Failed to refresh integration status:", err);
      });
    }, INTEGRATION_POLL_INTERVAL_MS);

    return () => window.clearInterval(timer);
  }, [incident, refreshIncidentSnapshot]);

  const refreshIncident = useCallback(async () => {
    await fetchIncident();
  }, [fetchIncident]);

  const refreshSummary = useCallback(async () => {
    if (!incidentId) return;

    setSummaryLoading(true);
    try {
      const nextSummary = await getIncidentSummary(incidentId);
      setSummary(nextSummary.summary_json ?? nextSummary.summary ?? null);
      setSummaryStatus(nextSummary.status ?? "pending");
      setSummaryVersion(typeof nextSummary.version === "number" ? nextSummary.version : null);
      setSummaryUpdatedAt(nextSummary.generated_at ?? null);
    } catch (error) {
      console.error("Failed to load live summary:", error);
      setSummary(null);
      setSummaryStatus("failed");
    } finally {
      setSummaryLoading(false);
    }
  }, [incidentId]);
  useEffect(() => {
    if (!incidentId) return;

    refreshSummary();
    const timer = window.setInterval(() => {
      refreshSummary();
    }, 30 * 60 * 1000);

    return () => window.clearInterval(timer);
  }, [incidentId, refreshSummary]);
  const refreshAttachments = useCallback(async () => {
    if (!incident) return;
    setAttachmentsLoading(true);
    try {
      const nextAttachments = await listAttachments(incident.id);
      setIncident((prev) => prev ? { ...prev, attachments: nextAttachments } : prev);
    } catch (err) {
      console.error("Failed to refresh attachments:", err);
    } finally {
      setAttachmentsLoading(false);
    }
  }, [incident]);

  async function handleRecordTiming(key: string) {
    if (!incident) return;
    await upsertStateTiming(incident.id, {
      state: key,
      entered_at: new Date().toISOString(),
    });
    await refreshIncident();
  }

  async function handleAddParticipant() {
    if (!incident || !participantName.trim()) return;
    const id = participantName
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "_")
      .replace(/(^_|_$)/g, "");
    try {
      await addParticipants(incident.id, {
        participants: [{ participant_id: id || `user_${Date.now()}`, name: participantName.trim() }],
      });
      await refreshIncident();
      setParticipantName("");
    } catch (error) {
      console.error("Error adding participant:", error);
      onError?.("Failed to add participant.");
    }
  }

  async function handleCloseCsoConfirm() {
    try {
      setShowCloseCsoModal(false);
      if (!incident?.id) {
        console.error("Invalid incident data");
        return;
      }
      if (!workflowConfig?.states?.length) {
        console.error("Workflow states are missing or empty");
        return;
      }
      const lastState = workflowConfig.states[workflowConfig.states.length - 1];

      if (!lastState?.name) {
        console.error("Invalid last state configuration");
        return;
      }
      await updateIncidentStatus(incident.id, { state: lastState.name });
      await refreshIncident();
    } catch (error) {
      console.error("Error closing incident:", error);
    }
  }

  async function handleAddTimelineEntry() {
    if (!incident || !timelineDescription.trim()) return;
    try {
      await addTimelineEntry(incident.id, {
        content: timelineDescription.trim(),
        entry_type: "update",
        timestamp: new Date().toISOString(),
        metadata: { title: timelineTitle.trim() || undefined },
      });
      await refreshIncident();
      setTimelineTitle("");
      setTimelineDescription("");
    } catch (error) {
      console.error("Error adding timeline entry:", error);
      onError?.("Failed to add timeline entry.");
    }
  }

  async function handleCreateNote(text: string) {
    if (!incident || !text.trim()) return;
    try {
      await createNote(incident.id, { text: text.trim() });
      await refreshIncident();
    } catch (error) {
      console.error("Error creating note:", error);
      onError?.("Failed to create note.");
    }
  }

  async function handleApproveRCA() {
    if (!incident) return;
    try {
      const updatedRca = await approveRCA(incident.id);
      setIsRcaApproved(Boolean(updatedRca.approved_at));
      setRcaApprovedBy(updatedRca.approved_by_name || updatedRca.approved_by || null);
      setRcaApprovedAt(updatedRca.approved_at ?? null);
      await refreshIncident();
    } catch (error) {
      console.error("Error approving RCA for incident:", error);
      // Surface the backend's actual message (e.g. the stakeholder gate:
      // "No stakeholders have been assigned…" / "Only assigned stakeholders…")
      // and rethrow so the caller knows the approval did not succeed.
      const message = error instanceof Error && error.message ? error.message : "Failed to approve RCA.";
      onError?.(message);
      throw error instanceof Error ? error : new Error(message);
    }
  }

  async function handleUpdateIncident(patch: Partial<Incident>) {
    if (!incident) throw new Error("No active incident");

    const payload = buildIncidentPatch(incident, patch);
    if (!payload) return;

    const result = await updateIncident(incident.id, payload);
    if (!result.success || !result.incident) {
      throw result.error ?? new Error("Failed to update incident");
    }

    setIncident(mergeApiResponse(incident, result.incident));
  }

  async function handleUpdateMetadata(metaPatch: Partial<OperationalMetadata>) {
    if (!incident) throw new Error("No active incident");

    const payload = buildMetadataPatch(metadata, metaPatch);
    if (!payload) return;

    const result = await updateIncident(incident.id, payload);
    if (!result.success || !result.incident) {
      throw result.error ?? new Error("Failed to update metadata");
    }

    const api = result.incident as unknown as IncidentDetailApi;
    setIncident(mergeApiResponse(incident, result.incident));
    setMetadata(extractMetadata(api));
  }

  async function handleStatusTransition(newState: string, note?: string) {
    if (!incident || incident.state === newState) return;

    const result = await updateIncidentStatus(incident.id, { state: newState, note });

    if (!result.success) {
      throw result.error ?? new Error(`Failed to transition to ${newState}`);
    }

    if (result.incident) {
      setIncident(mergeApiResponse(incident, result.incident));
    }
  }

  const handleAddBridge = useCallback(
    async (
      name: string,
      groupIds: string[],
      individuals: PeoplePickerUser[]
    ) => {
      if (!incident) return;
      setBridgeLoading(true);
      try {
        await createBridge(incident.id, {
          name,
          groupIds,
          participants: individuals.map((u) => ({
            id: u.id,
            displayName: u.displayName,
            email: u.email,
          })),
        });
        await refreshIncident();
      } catch (err) {
        console.error("Failed to create bridge:", err);
        throw err;
      } finally {
        setBridgeLoading(false);
      }
    },
    [incident, refreshIncident]
  );

  const handleAddBridgeParticipants = useCallback(
    async (
      bridgeId: string,
      groupIds: string[],
      individuals: PeoplePickerUser[]
    ): Promise<ParticipantResult | null> => {
      if (!incident) return null;
      setBridgeLoading(true);
      try {
        let combinedResult: ParticipantResult = { added: [], skipped: [], failed: [] };

        if (individuals.length > 0) {
          const individualsResult = await addBridgeParticipants(incident.id, bridgeId, {
            participants: individuals.map((u) => ({
              id: u.id,
              displayName: u.displayName,
              email: u.email,
            })),
          });
          combinedResult.added.push(...individualsResult.added);
          combinedResult.skipped.push(...individualsResult.skipped);
          combinedResult.failed.push(...individualsResult.failed);
        }

        if (groupIds.length > 0) {
          const groupsResult = await addBridgeGroups(incident.id, bridgeId, {
            groupIds,
          });
          combinedResult.added.push(...groupsResult.added);
          combinedResult.skipped.push(...groupsResult.skipped);
          combinedResult.failed.push(...groupsResult.failed);
        }

        await refreshIncident();
        return combinedResult;
      } catch (err) {
        console.error("Failed to add bridge participants:", err);
        onError?.("Failed to add participants to bridge.");
        return null;
      } finally {
        setBridgeLoading(false);
      }
    },
    [incident, refreshIncident, onError]
  );

  const handleJoinBridge = useCallback((bridge: Bridge) => {
    window.open(bridge.url, "_blank", "noopener,noreferrer");
  }, []);

  async function handleCreateActionItem(payload: { title: string; description: string; assignee: string; due_date: string }) {
    if (!incident) return;
    try {
      const created = await createActionItem(incident.id, payload);
      setActionItems((prev) => [...prev, created]);
      await refreshIncidentSnapshot();
    } catch (error) {
      console.error("Error creating action item:", error);
      onError?.("Failed to create action item.");
      throw error;
    }
  }

  async function handleUpdateActionItem(actionItemId: string, payload: { title?: string; description?: string; assignee?: string; status?: string; due_date?: string }) {
    if (!incident) return;
    try {
      const updated = await updateActionItem(incident.id, actionItemId, payload);
      setActionItems((prev) => prev.map((item) => item.id === actionItemId ? updated : item));
    } catch (error) {
      console.error("Error updating action item:", error);
      onError?.("Failed to update action item.");
      throw error;
    }
  }

  const handleUpdateLifecycleTimestamp = useCallback(
    async (stateName: string, timestamp: string | null) => {
      if (!incident || !timestamp) return;

      const rfc3339 = timestamp.endsWith("Z") ? timestamp : timestamp + "Z";

      await upsertStateTiming(incident.id, {
        state: stateName,
        entered_at: rfc3339,
      });

      await refreshIncident();
    },
    [incident, workflowConfig]
  );

  return {
    incident,
    participants,
    bridges,
    timelineEntries,
    loading,
    bridgeLoading,
    participantName,
    setParticipantName,
    timelineTitle,
    setTimelineTitle,
    timelineDescription,
    setTimelineDescription,
    isRcaApproved,
    rcaApprovedBy,
    rcaApprovedAt,
    showCloseCsoModal,
    setShowCloseCsoModal,
    activeIncidentId,
    handleRecordTiming,
    handleAddParticipant,
    handleCloseCsoConfirm,
    handleAddTimelineEntry,
    handleCreateNote,
    handleApproveRCA,
    handleUpdateIncident,
    handleUpdateMetadata,
    handleStatusTransition,
    handleAddBridge,
    handleAddBridgeParticipants,
    handleJoinBridge,
    handleUpdateLifecycleTimestamp,
    lifecycleTimestamps,
    derivedMetrics,
    metadata,
    refreshAttachments,
    attachmentsLoading,
    summary,
    summaryStatus,
    summaryVersion,
    summaryLoading,
    summaryUpdatedAt,
    refreshSummary,
    actionItems,
    handleCreateActionItem,
    handleUpdateActionItem,
  };
}

function extractMetadata(api: IncidentDetailApi): OperationalMetadata {
  const meta = api.metadata;
  const ext = meta?.extended_details;
  const flat = ext ?? meta ?? {};

  return {
    assignee: (flat as Record<string, unknown>).assignee as string ?? "",
    assigneeEmail: (flat as Record<string, unknown>).assignee_email as string ?? "",
    service: api.service ?? "",
    team: api.team ?? "",
    impactSummary: (flat as Record<string, unknown>).additional_notes as string ?? "",
    functionalSolutions: (flat as Record<string, unknown>).functional_solutions as string[] ?? [],
    causes: (flat as Record<string, unknown>).causes as string[] ?? [],
    components: (flat as Record<string, unknown>).components as string[] ?? [],
    regions: (flat as Record<string, unknown>).regions as string[] ?? [],
    customers: (flat as Record<string, unknown>).customers as string[] ?? [],
    impactedEnvironments: (flat as Record<string, unknown>).impacted_environments as string[] ?? [],
    sourceOfRequests: (flat as Record<string, unknown>).source_of_requests as string[] ?? [],
    impacts: (flat as Record<string, unknown>).impacts as string[] ?? [],
    classifications: (flat as Record<string, unknown>).classifications as string[] ?? [],
    mttd: (flat as Record<string, unknown>).mttd as string ?? "",
  };
}

function extractBridges(api: IncidentDetailApi): Bridge[] {
  if (api.bridges && api.bridges.length > 0) {
    return api.bridges.map((b) => ({
      id: b.id,
      incidentId: api.id ?? "",
      title: b.title,
      provider: b.provider,
      externalId: "",
      url: b.url,
      purpose: b.purpose,
      active: b.active,
      startedAt: b.started_at,
      endedAt: b.ended_at,
      metadata: {},
      createdAt: b.started_at ?? "",
      participants: b.participants?.map((p) => ({
        participant_id: p.participant_id,
        name: p.name,
        joined_at: p.joined_at,
      })) ?? [],
    }));
  }

  if (api.bridgeUrl || (api.metadata?.bridge?.bridge_id)) {
    const url = api.bridgeUrl ?? "";
    const metaBridge = api.metadata?.bridge;
    const state = api.current_state ?? "";
    return [
      {
        id: metaBridge?.bridge_id ?? `${api.id ?? "inc"}-bridge-legacy`,
        incidentId: api.id ?? "",
        title: metaBridge?.name ?? "Bridge Meeting",
        provider: "teams",
        externalId: metaBridge?.bridge_id ?? "",
        url,
        purpose: "Incident coordination",
        active: true,
        startedAt: api.created_at,
        endedAt: undefined,
        metadata: {},
        createdAt: api.created_at ?? "",
        participants: [],
      },
    ];
  }

  return [];
}

function normalizeBridgeFromApi(bridge: Bridge): Bridge {
  const raw = bridge as Bridge & {
    incident_id?: string;
    external_id?: string;
    created_at?: string;
  };
  const externalId = bridge.externalId ?? raw.external_id ?? "";
  const createdAt = bridge.createdAt ?? raw.created_at ?? "";

  return {
    ...bridge,
    incidentId: bridge.incidentId ?? raw.incident_id ?? "",
    externalId,
    title: (bridge.metadata as Record<string, unknown>)?.meeting_subject as string ?? externalId,
    active: true,
    startedAt: createdAt,
    endedAt: undefined,
    createdAt,
    participants: extractBridgeParticipants(bridge.metadata),
  };
}

function extractBridgeParticipants(metadata: Record<string, unknown> | undefined): import("../../../types/bridge").BridgeParticipant[] {
  if (!metadata) return [];

  const participants = metadata.participants;
  if (!Array.isArray(participants)) return [];

  return participants.map((p) => {
    if (typeof p === "string") {
      return { email: p, displayName: "", source: "legacy" };
    }
    const obj = p as Record<string, unknown>;
    return {
      email: (obj.email as string) ?? "",
      displayName: (obj.displayName as string) ?? "",
      source: (obj.source as "group" | "individual" | "legacy") ?? "legacy",
      sourceId: obj.sourceId as string | undefined,
    };
  });
}
