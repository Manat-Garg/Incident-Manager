import { useState, useCallback } from "react";
import { useNavigate } from "react-router-dom";
import { createIncident } from "../../../api/endpoints/incidents";
import { IncidentSeverity } from "../../../types/incident";
import { toCreateIncidentInput } from "../api/createIncidentAdapter";
import { QuickIncidentFormData, FieldErrors, initialQuickFormData } from "../types";

export type CreateIncidentStatus = "idle" | "loading" | "success" | "error";

export function useCreateIncident() {
  const navigate = useNavigate();

  const [status, setStatus] = useState<CreateIncidentStatus>("idle");
  const [error, setError] = useState<string | null>(null);

  const validate = useCallback((form: QuickIncidentFormData): FieldErrors => {
    const errors: FieldErrors = {};
    if (!form.title.trim()) {
      errors.title = "Title is required";
    }
    if (!form.service.trim()) {
      errors.service = "Service is required";
    }
    if (!form.team.trim()) {
      errors.team = "Team is required";
    }
    return errors;
  }, []);

  const submit = useCallback(
    async (form: QuickIncidentFormData): Promise<boolean> => {
      const errors = validate(form);
      if (Object.keys(errors).length > 0) {
        return false;
      }

      setStatus("loading");
      setError(null);

      try {
        const input = toCreateIncidentInput(form);
        const incident = await createIncident(input);
        setStatus("success");
        navigate(`/incident/${incident.id}`);
        return true;
      } catch (err) {
        setStatus("error");
        setError(err instanceof Error ? err.message : "Failed to create incident");
        return false;
      }
    },
    [navigate, validate]
  );

  const reset = useCallback(() => {
    setStatus("idle");
    setError(null);
  }, []);

  return {
    status,
    error,
    submit,
    reset,
    validate,
  };
}
