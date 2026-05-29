import { useEffect, useState, useCallback, useMemo } from "react";
import { getIncidentById } from "../../../api/endpoints/incidents";
import { addParticipants, listParticipants } from "../../../api/endpoints/participants";
import { addTimelineEntry, getTimeline } from "../../../api/endpoints/timeline";
import { getTimings } from "../../../api/endpoints/timings";
import { updateOrApproveRCA } from "../../../api/endpoints/rca";
import { listAttachments } from "../../../api/endpoints/attachments";
import {
  updateIncident,
  updateIncidentStatus,
  updateIncidentLifecycle,
} from "../../../api/incidents";
import { createBridge } from "../../../api/endpoints/bridges";
import {
  Incident,
  IncidentDetailApi,
  IncidentSeverity,
  IncidentParticipantRef,
} from "../../../types/incident";
import { Bridge, BridgeInput } from "../../../types/bridge";
import { Participant } from "../../../types/participant";
import { TimelineEntry, Timing } from "../../../types/timeline";
import { mapIncidentDetailApiToIncident } from "../../incidents/mappers/apiToView";
import {
  extractLifecycleTimestamps,
  computeLifecycleMetrics,
  getTimingKeyForState,
} from "../utils/lifecycle";
import { WorkflowConfig } from "../../../types/workflow";

export type OperationalMetadata = {
  assignee: string;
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
};

const initialMetadata: OperationalMetadata = {
  assignee: "",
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
};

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
    const currentUrls = current.importantUrls ?? [];
    if (JSON.stringify(currentUrls) !== JSON.stringify(patch.importantUrls)) {
      payload.importantUrls = patch.importantUrls;
    }
  }

  if (patch.attachments !== undefined) {
    if (JSON.stringify(current.attachments) !== JSON.stringify(patch.attachments)) {
      payload.attachments = patch.attachments;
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
  if (Array.isArray(api.importantUrls)) next.importantUrls = api.importantUrls as string[];
  // Attachments are loaded separately via listAttachments(); do not merge here.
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
  const [timings, setTimings] = useState<Timing[]>([]);
  const [loading, setLoading] = useState(true);
  const [bridgeLoading, setBridgeLoading] = useState(false);
  const [participantName, setParticipantName] = useState("");
  const [timelineTitle, setTimelineTitle] = useState("");
  const [timelineDescription, setTimelineDescription] = useState("");
  const [isRcaApproved, setIsRcaApproved] = useState<boolean | null>(null);
  const [showCloseCsoModal, setShowCloseCsoModal] = useState(false);
  const [metadata, setMetadata] = useState<OperationalMetadata>(initialMetadata);

  const activeIncidentId = incident?.id ?? incidentId ?? "";

  // --------------------------------------------------------------------------
  // Derived lifecycle state — single source of truth
  // --------------------------------------------------------------------------
  // lifecycleTimestamps is DERIVED from:
  //   1. incident.created_at  (initial state timestamp)
  //   2. timings[]            (backend timing records)
  //   3. workflowConfig       (state → timingKey mappings)
  //
  // derivedMetrics is DERIVED from:
  //   1. lifecycleTimestamps
  //   2. workflowConfig       (timingLabels for display)
  //
  // Neither is stored in useState. They recompute automatically whenever
  // timings or workflowConfig change. This eliminates stale state bugs.
  // --------------------------------------------------------------------------

  const lifecycleTimestamps = useMemo(() => {
    if (!incident) return null;
    return extractLifecycleTimestamps(incident.created_at, timings, workflowConfig);
  }, [incident, timings, workflowConfig]);

  const derivedMetrics = useMemo(() => {
    if (!lifecycleTimestamps) return null;
    return computeLifecycleMetrics(lifecycleTimestamps, workflowConfig);
  }, [lifecycleTimestamps, workflowConfig]);

  useEffect(() => {
    async function fetchIncidentData() {
      setLoading(true);
      setIncident(null);
      setParticipants([]);
      setBridges([]);
      setTimelineEntries([]);
      setTimings([]);
      setMetadata(initialMetadata);
      setIsRcaApproved(null);

      try {
        if (!incidentId) {
          setLoading(false);
          return;
        }

        const incidentData = await getIncidentById(incidentId);
        const api = incidentData as IncidentDetailApi;
        const mapped = mapIncidentDetailApiToIncident(api);
        setIncident(mapped);
        setMetadata(extractMetadata(api));
        setBridges(extractBridges(api));

        const [nextParticipants, nextTimeline, nextTimings, nextAttachments] = await Promise.all([
          listParticipants(mapped.id),
          getTimeline(mapped.id),
          getTimings(mapped.id),
          listAttachments(mapped.id),
        ]);

        setParticipants(nextParticipants);
        setTimelineEntries(nextTimeline);
        setTimings(nextTimings);
        setIncident((prev) => prev ? { ...prev, attachments: nextAttachments } : prev);
      } catch (err) {
        console.error("Failed to load incident detail:", err);
      } finally {
        setLoading(false);
      }
    }

    fetchIncidentData();
  }, [incidentId]);

  async function handleRecordTiming(key: string) {
    if (!incident) return;
    const result = await updateIncidentLifecycle(incident.id, {
      key,
      recordedAt: new Date().toISOString(),
    });
    if (result.success) {
      // Refetch timings — lifecycleTimestamps and derivedMetrics will
      // recompute automatically via useMemo.
      const nextTimings = await getTimings(incident.id);
      setTimings(nextTimings);
    }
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
      const nextParticipants = await listParticipants(incident.id);
      setParticipants(nextParticipants);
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
      const nextTimeline = await getTimeline(incident.id);
      setTimelineEntries(nextTimeline);
      setTimelineTitle("");
      setTimelineDescription("");
    } catch (error) {
      console.error("Error adding timeline entry:", error);
      onError?.("Failed to add timeline entry.");
    }
  }

  async function handleApproveRCA() {
    if (!incident) return;
    try {
      const updatedRca = await updateOrApproveRCA(incident.id, { approved: true });
      setIsRcaApproved(Boolean(updatedRca.approved_at));
    } catch (error) {
      console.error("Error approving RCA for incident:", error);
      onError?.("Failed to approve RCA.");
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

  const refreshIncident = useCallback(async () => {
    if (!incidentId) return;
    try {
      const incidentData = await getIncidentById(incidentId);
      const api = incidentData as IncidentDetailApi;
      const mapped = mapIncidentDetailApiToIncident(api);
      const nextAttachments = await listAttachments(mapped.id);
      setIncident({ ...mapped, attachments: nextAttachments });
      setMetadata(extractMetadata(api));
      setBridges(extractBridges(api));

      const [nextParticipants, nextTimeline, nextTimings] = await Promise.all([
        listParticipants(mapped.id),
        getTimeline(mapped.id),
        getTimings(mapped.id),
      ]);

      setParticipants(nextParticipants);
      setTimelineEntries(nextTimeline);
      setTimings(nextTimings);
    } catch (error) {
      console.error("Error refreshing incident:", error);
      onError?.("Failed to refresh incident data.");
    }
  }, [incidentId]);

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
    async (input: BridgeInput) => {
      if (!incident) return;
      setBridgeLoading(true);
      try {
        await createBridge(incident.id, input);
        // Refresh incident to reconcile bridges from source of truth.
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

  const handleJoinBridge = useCallback((bridge: Bridge) => {
    window.open(bridge.url, "_blank", "noopener,noreferrer");
  }, []);

  const handleUpdateLifecycleTimestamp = useCallback(
    async (stateName: string, timestamp: string | null) => {
      if (!incident || !timestamp) return;

      const timingKey = getTimingKeyForState(stateName, workflowConfig);

      const result = await updateIncidentLifecycle(incident.id, {
        key: timingKey,
        recordedAt: timestamp,
      });

      if (result.success) {
        // Refetch timings — do NOT mutate lifecycleTimestamps locally.
        // The useMemo derivation will recompute automatically.
        const nextTimings = await getTimings(incident.id);
        setTimings(nextTimings);
      }
    },
    [incident, workflowConfig]
  );

  return {
    incident,
    participants,
    bridges,
    timelineEntries,
    timings,
    loading,
    bridgeLoading,
    participantName,
    setParticipantName,
    timelineTitle,
    setTimelineTitle,
    timelineDescription,
    setTimelineDescription,
    isRcaApproved,
    showCloseCsoModal,
    setShowCloseCsoModal,
    activeIncidentId,
    handleRecordTiming,
    handleAddParticipant,
    handleCloseCsoConfirm,
    handleAddTimelineEntry,
    handleApproveRCA,
    handleUpdateIncident,
    handleUpdateMetadata,
    handleStatusTransition,
    handleAddBridge,
    handleJoinBridge,
    handleUpdateLifecycleTimestamp,
    lifecycleTimestamps,
    derivedMetrics,
    metadata,
  };
}

function extractMetadata(api: IncidentDetailApi): OperationalMetadata {
  const meta = api.metadata;
  const ext = meta?.extended_details;
  const flat = ext ?? meta ?? {};

  return {
    assignee: (flat as Record<string, unknown>).assignee as string ?? "",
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
  };
}

function extractBridges(api: IncidentDetailApi): Bridge[] {
  if (api.bridges && api.bridges.length > 0) {
    return api.bridges.map((b) => ({
      id: b.id,
      title: b.title,
      provider: b.provider,
      url: b.url,
      purpose: b.purpose,
      active: b.active,
      startedAt: b.started_at,
      endedAt: b.ended_at,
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
        title: metaBridge?.name ?? "Bridge Meeting",
        provider: "teams",
        url,
        purpose: "Incident coordination",
        active: true,
        startedAt: api.created_at,
        endedAt: undefined,
        participants: [],
      },
    ];
  }

  return [];
}
