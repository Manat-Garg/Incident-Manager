export interface BridgeParticipant {
  email: string;
  displayName: string;
  source: "group" | "individual" | "legacy";
  sourceId?: string;
}

export interface Bridge {
  id: string;
  incidentId: string;
  provider: string;
  externalId: string;
  url: string;
  metadata: Record<string, unknown>;
  createdAt: string;
  startedAt: string;
  endedAt?: string;
  title: string;
  active: boolean;
  participants: BridgeParticipant[];
}

export interface CreateBridgeInput {
  name: string;
  groupIds: string[];
  participants: {
    id: string;
    displayName: string;
    email: string;
  }[];
}

export interface AddParticipantsInput {
  participants: {
    id: string;
    displayName: string;
    email: string;
  }[];
}

export interface AddGroupsInput {
  groupIds: string[];
}

export interface ParticipantResult {
  added: { email: string; displayName: string; source: string; sourceId?: string }[];
  skipped: { email: string; displayName: string; reason: string }[];
  failed: { email: string; displayName: string; error: string }[];
}

export interface MeetingParticipant {
  id: string;
  display_name: string;
  email: string;
  status?: string;
}
