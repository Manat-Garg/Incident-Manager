import { CreateIncidentInput, CreateIncidentRequest } from "../../types/incident";

export function toCreateIncidentRequest(input: CreateIncidentInput): CreateIncidentRequest {
  const bridges =
    input.bridge && input.bridge.mode !== "none"
      ? [
          {
            provider: input.bridge.provider || "teams",
            mode: input.bridge.mode,
            bridge_id:
              input.bridge.mode === "existing"
                ? input.bridge.bridge_id
                : undefined,
            name: input.bridge.name,
          },
        ]
      : undefined;

  return {
    title: input.title.trim(),
    description: input.description?.trim() || "",
    severity: input.severity,
    service: input.service,
    workflow: input.workflow ?? { name: "default" },
    customer: input.customer,
    assignment: input.assignment,
    bridges,
    important_urls: input.important_urls?.filter(Boolean),
    extended_details: input.extended_details,
    time_to_detect: input.time_to_detect,
  };
}
