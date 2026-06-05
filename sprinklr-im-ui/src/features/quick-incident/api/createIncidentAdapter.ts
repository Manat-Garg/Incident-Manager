import { QuickIncidentFormData } from "../types";
import { CreateIncidentInput } from "../../../types/incident";

export function toCreateIncidentInput(form: QuickIncidentFormData): CreateIncidentInput {
  return {
    title: form.title.trim(),
    description: form.description.trim() || undefined,
    severity: form.severity,
    service: form.service || undefined,
    workflow: { name: "default" },
    assignment: {
      team_id: form.team.trim(),
    },
    bridge: {
      provider: "teams",
      mode: "create",
      name: `${form.title.trim()} Bridge`,
    },
  };
}
