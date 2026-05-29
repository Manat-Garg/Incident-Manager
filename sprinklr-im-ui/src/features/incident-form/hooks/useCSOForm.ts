import { FormEvent, useState, type ChangeEvent, type DragEvent } from "react";
import { createIncident, getIncidents } from "../../../api/endpoints/incidents";
import { useFormOptions } from "./useFormOptions";
import { FormState, initialFormState } from "../types/form";

export function useCSOForm() {
  const formOptions = useFormOptions();

  const [form, setForm] = useState<FormState>(initialFormState);
  const [isSaving, setIsSaving] = useState(false);
  const [success, setSuccess] = useState<string | null>(null);
  const [assignee, setAssignee] = useState("");
  const [functionalSolution, setFunctionalSolution] = useState<string[]>([]);
  const [cause, setCause] = useState<string[]>([]);
  const [customerSelections, setCustomerSelections] = useState<string[]>([]);
  const [impactedEnvs, setImpactedEnvs] = useState<string[]>([]);
  const [regions, setRegions] = useState<string[]>([]);
  const [sources, setSources] = useState<string[]>([]);
  const [components, setComponents] = useState<string[]>([]);
  const [attachmentFiles, setAttachmentFiles] = useState<File[]>([]);

  function updateField<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  function handleCustomerSelection(next: string[]) {
    if (next.includes("No customer impact") && next.length > 1) {
      setCustomerSelections(next.filter((value) => value !== "No customer impact"));
      return;
    }
    if (next.includes("No customer impact")) {
      setCustomerSelections(["No customer impact"]);
      return;
    }
    setCustomerSelections(next);
  }

  function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(event.target.files ?? []);
    if (files.length) {
      setAttachmentFiles((prev) => [...prev, ...files]);
    }
  }

  function handleDrop(event: DragEvent<HTMLDivElement>) {
    event.preventDefault();
    const files = Array.from(event.dataTransfer.files ?? []);
    if (files.length) {
      setAttachmentFiles((prev) => [...prev, ...files]);
    }
  }

  function resetForm() {
    setForm(initialFormState);
    setAssignee("");
    setFunctionalSolution([]);
    setCause([]);
    setCustomerSelections([]);
    setImpactedEnvs([]);
    setRegions([]);
    setSources([]);
    setComponents([]);
    setAttachmentFiles([]);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSuccess(null);

    if (!form.title.trim()) {
      setSuccess(null);
      return;
    }

    if (!form.service.trim() || !form.team.trim()) {
      setSuccess(null);
      return;
    }

    setIsSaving(true);
    try {
      const created = await createIncident({
        title: form.title,
        description: form.description,
        severity: form.severity,
        service: form.service,
        workflow: {
          name: "default",
        },
        customer: form.customer
          ? {
              customer_id: form.customer,
            }
          : undefined,
        assignment: {
          team_id: form.team,
          incident_commander: assignee || undefined,
        },
        bridge:
          form.bridgeMode !== "none"
            ? {
                provider: "teams",
                mode: form.bridgeMode,
                bridge_id: form.bridgeMode === "existing" ? form.bridgeId : undefined,
                name: form.bridgeMode === "create" ? `${form.severity} War Room` : undefined,
              }
            : undefined,
        important_urls: form.importantUrls.filter(Boolean),
        extended_details: {
          assignee: assignee || undefined,
          functional_solutions: functionalSolution,
          causes: cause,
          customers: customerSelections,
          impacted_environments: impactedEnvs,
          regions: regions,
          source_of_requests: sources,
          components: components,
          attachments: [],
          additional_notes: form.description,
        },
        time_to_detect: form.timeToDetect || undefined,
      });

      let incidentCountText = "";
      try {
        const allIncidents = await getIncidents();
        incidentCountText = ` Current incident count: ${allIncidents.length}.`;
      } catch {
        incidentCountText = "";
      }

      setSuccess(`Created ${created.id}. Synced with IM-core.${incidentCountText}`);
      resetForm();
    } catch {
      setSuccess(null);
    } finally {
      setIsSaving(false);
    }
  }

  return {
    form,
    updateField,
    isSaving,
    success,
    assignee,
    setAssignee,
    functionalSolution,
    setFunctionalSolution,
    cause,
    setCause,
    customerSelections,
    setCustomerSelections: handleCustomerSelection,
    impactedEnvs,
    setImpactedEnvs,
    regions,
    setRegions,
    sources,
    setSources,
    components,
    setComponents,
    attachmentFiles,
    setAttachmentFiles,
    handleFileChange,
    handleDrop,
    handleSubmit,
    ...formOptions,
  };
}
