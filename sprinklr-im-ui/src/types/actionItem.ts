export type ActionItemInput = {
  title: string;
  description?: string;
  assignee?: string;
  due_date?: string;
};

export type ActionItem = {
  id: string;
  incident_id: string;
  incident_display_id?: string;
  title: string;
  description: string;
  assignee: string;
  status: string;
  due_date?: string;
  external_ticket_id?: string;
  external_ticket_url?: string;
  created_by?: string;
  updated_by?: string;
  created_at: string;
  updated_at: string;
};
