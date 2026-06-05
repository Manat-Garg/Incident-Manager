export interface Attachment {
  id: string;
  file_name: string;
  size: number;
  content_type: string;
  uploaded_at: string;
  uploaded_by?: string;
  url?: string;
  /** Optional fields from backend response */
  name?: string;
  path?: string;
  incident_id?: string;
}
