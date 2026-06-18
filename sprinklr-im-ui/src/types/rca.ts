export interface RCA {
  status: string;
  content: {
    summary: string;
    description: string;
  };
  generated_at: string;
  last_modified_at: string;
  approved_by?: string;
  approved_by_name?: string;
  approved_at?: string;
}

export interface UpdateRCARequest {
  content?: {
    summary: string;
    description: string;
  };
  approved?: boolean;
}