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
