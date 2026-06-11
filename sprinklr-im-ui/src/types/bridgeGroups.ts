export interface BridgeGroup {
  id: string;
  name: string;
  memberCount: number;
}

export interface BridgeGroupMember {
  id: string;
  userId: string;
  displayName: string;
  email: string;
  createdAt: string;
}

export interface BridgeGroupDetail {
  id: string;
  name: string;
  members: BridgeGroupMember[];
}

export interface CreateGroupRequest {
  name: string;
}

export interface AddMembersRequest {
  members: {
    userId: string;
    displayName: string;
    email: string;
  }[];
}
