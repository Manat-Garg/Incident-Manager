// NOTE: Bridge feature is NOT IMPLEMENTED. These types are placeholder
// and should be IGNORED during review until the bridge workflow is wired end-to-end.

export interface BridgeParticipant {
  participant_id: string;
  name: string;
  joined_at: string;
}

export interface Bridge {
  id: string;
  title: string;
  provider: string;
  url: string;
  purpose?: string;
  active: boolean;
  startedAt: string;
  endedAt?: string;
  participants: BridgeParticipant[];
}

export type BridgeInput = {
  title: string;
  provider: string;
  url: string;
  purpose?: string;
};
