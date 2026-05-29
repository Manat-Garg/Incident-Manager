import { IncidentSeverity } from "../../../types/incident";

export type BridgeMode = "none" | "create" | "existing";

export type FormState = {
  title: string;
  severity: IncidentSeverity;
  timeToDetect: string;
  service: string;
  team: string;
  bridgeMode: BridgeMode;
  bridgeId: string;
  customer: string;
  stakeholders: string;
  description: string;
  importantUrls: string[];
  functionalSolutions: string[];
  causes: string[];
  components: string[];
  regions: string[];
};

export const initialFormState: FormState = {
  title: "",
  severity: "SEV2",
  timeToDetect: "",
  service: "",
  team: "",
  bridgeMode: "none",
  bridgeId: "",
  customer: "",
  stakeholders: "",
  description: "",
  importantUrls: [],
  functionalSolutions: [],
  causes: [],
  components: [],
  regions: [],
};

export type MultiSelectProps = {
  label: string;
  options: string[];
  values: string[];
  onChange: (next: string[]) => void;
  placeholder?: string;
};
