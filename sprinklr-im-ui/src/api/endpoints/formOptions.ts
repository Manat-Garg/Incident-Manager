import { request } from "../client";

export interface FormOptionEntry {
  key: string;
  label: string;
}

export interface FormOptionsCategory {
  display_name: string;
  values: FormOptionEntry[];
}

export interface FormOptionsResponse {
  services: FormOptionsCategory;
  teams: FormOptionsCategory;
  severities: FormOptionsCategory;
  customers: FormOptionsCategory;
  environments: FormOptionsCategory;
  regions: FormOptionsCategory;
  sources: FormOptionsCategory;
  causes: FormOptionsCategory;
  solutions: FormOptionsCategory;
  components: FormOptionsCategory;
  stakeholders: FormOptionsCategory;
  impacts: FormOptionsCategory;
  classifications: FormOptionsCategory;
}

export async function getFormOptions(): Promise<FormOptionsResponse> {
  return request<FormOptionsResponse>("/api/form-options", { method: "GET" });
}

export async function getFormOptionCategory(category: string): Promise<FormOptionEntry[]> {
  const response = await request<Record<string, FormOptionEntry[]>>(
    `/api/form-options/${category}`,
    { method: "GET" }
  );
  return response[category] ?? [];
}

export async function getServices(): Promise<string[]> {
  return request<string[]>("/api/services", { method: "GET" });
}
