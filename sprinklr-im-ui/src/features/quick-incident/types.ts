import { IncidentSeverity } from "../../types/incident";

export type QuickIncidentFormData = {
  title: string;
  severity: IncidentSeverity;
  service: string;
  team: string;
  description: string;
};

export const initialQuickFormData: QuickIncidentFormData = {
  title: "",
  severity: "SEV2",
  service: "",
  team: "",
  description: "",
};

export type FieldErrors = {
  title?: string;
  service?: string;
  team?: string;
};
