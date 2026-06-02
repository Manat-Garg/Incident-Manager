import { request, requestBlob } from "../client";
import type { Attachment } from "../../types/attachment";

type ListAttachmentsResponse = {
  attachments: Attachment[];
};

export async function listAttachments(incidentId: string): Promise<Attachment[]> {
  const response = await request<ListAttachmentsResponse>(`/api/incidents/${incidentId}/attachments`, { method: "GET" });
  return response.attachments;
}

export async function uploadAttachment(incidentId: string, file: File): Promise<Attachment> {
  const formData = new FormData();
  formData.append("file", file);
  return request<Attachment>(`/api/incidents/${incidentId}/attachments`, {
    method: "POST",
    body: formData,
  });
}

export async function deleteAttachment(attachmentId: string): Promise<void> {
  return request<void>(`/api/attachments/${attachmentId}`, { method: "DELETE" });
}

export async function downloadAttachment(attachmentId: string): Promise<Blob> {
  return requestBlob(`/api/attachments/${attachmentId}/download`, { method: "GET" });
}
