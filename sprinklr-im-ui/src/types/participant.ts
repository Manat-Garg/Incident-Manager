export interface Participant {
  participant_id: string;
  role: string;
  joined_at: string;
}

export interface AddParticipantsRequest {
  participants: Array<{
    participant_id: string;
    name: string;
  }>;
}

export interface ParticipantsResponse {
  participants: Participant[];
}

export interface AssignRoleRequest {
  participant_id: string;
  role: string;
}
