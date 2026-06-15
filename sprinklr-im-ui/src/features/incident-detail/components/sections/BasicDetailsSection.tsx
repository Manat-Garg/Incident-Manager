import { useState, useCallback } from "react";
import { Incident, IncidentSeverity } from "../../../../types/incident";
import { WorkflowConfig } from "../../../../types/workflow";
import { OperationalMetadata } from "../../hooks/useIncidentDetail";
import { severityTone } from "../../utils/lifecycle";
import { statusTone } from "../../utils/workflow";
import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";
import { useFormOptions } from "../../../incident-form/hooks/useFormOptions";
import { getServiceLabel, getTeamLabel, normalizeServiceValue, normalizeTeamValue } from "../../../../utils/serviceTeamNormalize";
import QuickLinks from "./QuickLinks";
import PeoplePicker from "../../../../components/common/PeoplePicker";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";

type BasicDetailsSectionProps = {
  incident: Incident | null;
  metadata: OperationalMetadata;
  workflowConfig?: WorkflowConfig;
  onSave: (patch: Partial<Incident>, metadataPatch: Partial<OperationalMetadata>) => Promise<void>;
  jiraUrl?: string;
  bridgeUrl?: string;
};

export default function BasicDetailsSection({ incident, metadata, workflowConfig, onSave, jiraUrl, bridgeUrl }: BasicDetailsSectionProps) {
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [draftIncident, setDraftIncident] = useState<Partial<Incident>>({});
  const [draftMeta, setDraftMeta] = useState<Partial<OperationalMetadata>>({});
  const { serviceOptions, teamOptions, severityOptions } = useFormOptions();

  const enterEdit = useCallback(() => {
    setDraftIncident({
      title: incident?.title ?? "",
      severity: incident?.severity ?? "SEV3",
      description: incident?.description ?? "",
    });
    setDraftMeta({
      ...metadata,
      service: normalizeServiceValue(metadata.service ?? ""),
      team: normalizeTeamValue(metadata.team ?? ""),
    });
    setError(null);
    setIsEditing(true);
  }, [incident, metadata]);

  const handleCancel = useCallback(() => {
    setIsEditing(false);
    setError(null);
  }, []);

  const handleSave = useCallback(async () => {
    setIsSaving(true);
    setError(null);
    try {
      const patch: Partial<Incident> = {};
      if (draftIncident.title !== incident?.title) patch.title = draftIncident.title;
      if (draftIncident.severity !== incident?.severity) patch.severity = draftIncident.severity as IncidentSeverity;
      if (draftIncident.description !== incident?.description) patch.description = draftIncident.description;

      const metaPatch: Partial<OperationalMetadata> = {};
      for (const key of Object.keys(draftMeta) as Array<keyof OperationalMetadata>) {
        const newVal = draftMeta[key];
        const oldVal = metadata[key];
        if (JSON.stringify(newVal) !== JSON.stringify(oldVal)) {
          (metaPatch as Record<string, unknown>)[key] = newVal;
        }
      }

      await onSave(patch, metaPatch);
      setIsEditing(false);
    } catch {
      setError("Failed to save changes.");
    } finally {
      setIsSaving(false);
    }
  }, [draftIncident, draftMeta, incident, metadata, onSave]);

  if (!incident) {
    return (
      <div className="basic-details">
        <div className="muted-text">Loading incident data...</div>
      </div>
    );
  }

  if (isEditing) {
    return (
      <div className="basic-details basic-details-editing">
        <div className="basic-details-header">
          <div className="basic-details-badges-row">
            <select
              className="filter-select"
              value={draftIncident.severity}
              onChange={(e) => setDraftIncident((p) => ({ ...p, severity: e.target.value as IncidentSeverity }))}
              disabled={isSaving}
            >
              {severityOptions.map((o) => (
                <option key={o.key} value={o.key}>{o.label}</option>
              ))}
            </select>
          </div>
          <div className="basic-details-actions">
            <button className="topbar-button" type="button" onClick={handleSave} disabled={isSaving}>
              {isSaving ? "Saving..." : "Save"}
            </button>
            <button className="topbar-button ghost" type="button" onClick={handleCancel} disabled={isSaving}>
              Cancel
            </button>
          </div>
        </div>

        <div className="basic-details-title-row">
          <input
            className="search-input basic-details-title-input"
            value={draftIncident.title}
            onChange={(e) => setDraftIncident((p) => ({ ...p, title: e.target.value }))}
            placeholder="Incident title"
            disabled={isSaving}
          />
          <span className="basic-details-id">{incident.displayId ?? incident.id}</span>
        </div>

        <textarea
          className="search-input basic-details-desc-input"
          rows={3}
          value={draftIncident.description}
          onChange={(e) => setDraftIncident((p) => ({ ...p, description: e.target.value }))}
          placeholder="Incident description"
          disabled={isSaving}
        />

        <div className="basic-details-meta-grid">
          <div className="basic-details-meta-item">
            <label>Assignee</label>
            <PeoplePicker
              value={(draftMeta.assignee ?? metadata.assignee)
                ? { id: "", displayName: draftMeta.assignee ?? metadata.assignee, email: (draftMeta.assigneeEmail ?? metadata.assigneeEmail) || (draftMeta.assignee ?? metadata.assignee) }
                : null}
              onChange={(user: PeoplePickerUser | null) => setDraftMeta((p) => ({ ...p, assignee: user?.displayName ?? "", assigneeEmail: user?.email ?? "" }))}
              placeholder="Unassigned"
              className="basic-details-assignee-picker"
            />
          </div>
          <div className="basic-details-meta-item">
            <label>Service</label>
            <select
              className="filter-select"
              value={draftMeta.service ?? metadata.service ?? ""}
              onChange={(e) => setDraftMeta((p) => ({ ...p, service: e.target.value }))}
              disabled={isSaving}
            >
              <option value="">Select affected service...</option>
              {serviceOptions.map((opt) => (
                <option key={opt.key} value={opt.key}>{opt.label}</option>
              ))}
            </select>
          </div>
          <div className="basic-details-meta-item">
            <label>Team</label>
            <select
              className="filter-select"
              value={draftMeta.team ?? metadata.team ?? ""}
              onChange={(e) => setDraftMeta((p) => ({ ...p, team: e.target.value }))}
              disabled={isSaving}
            >
              <option value="">Select owning team...</option>
              {teamOptions.map((opt) => (
                <option key={opt.key} value={opt.key}>{opt.label}</option>
              ))}
            </select>
          </div>
        </div>

        {error ? <div className="editable-error">{error}</div> : null}
      </div>
    );
  }

  return (
    <div className="basic-details">
      <div className="basic-details-header">
        <div className="basic-details-badges-row">
          <span className={`badge ${severityTone(incident.severity)}`}>
            {incident.severity?.toUpperCase()}
          </span>
          <span className={`badge ${statusTone(incident.state, workflowConfig)}`}>
            {incident.state?.toUpperCase()}
          </span>
        </div>
        <PermissionButton
          requires={INCIDENT_UPDATE}
          mode="hidden"
          className="topbar-button"
          onClick={enterEdit}
        >
          Edit
        </PermissionButton>
      </div>

      <div className="basic-details-title-row">
        <div className="basic-details-title-group">
          <h2 className="basic-details-title">{incident.title}</h2>
          <span className="basic-details-id">{incident.displayId ?? incident.id}</span>
        </div>
        <QuickLinks jiraUrl={jiraUrl} bridgeUrl={bridgeUrl} />
      </div>

      <p className="basic-details-description">
        {incident.description || "No description provided."}
      </p>

        <div className="basic-details-meta-grid">
          <div className="basic-details-meta-item">
            <span className="basic-details-meta-label">Assignee</span>
            <span className="basic-details-meta-value">{metadata.assignee || "—"}</span>
          </div>
          <div className="basic-details-meta-item">
            <span className="basic-details-meta-label">Service</span>
            <span className="basic-details-meta-value">{getServiceLabel(metadata.service) || "—"}</span>
          </div>
          <div className="basic-details-meta-item">
            <span className="basic-details-meta-label">Team</span>
            <span className="basic-details-meta-value">{getTeamLabel(metadata.team) || "—"}</span>
          </div>
        <div className="basic-details-meta-item">
          <span className="basic-details-meta-label">Created</span>
          <span className="basic-details-meta-value">
            {new Date(incident.created_at).toLocaleString()}
          </span>
        </div>
        <div className="basic-details-meta-item">
          <span className="basic-details-meta-label">Updated</span>
          <span className="basic-details-meta-value">
            {new Date(incident.updated_at).toLocaleString()}
          </span>
        </div>
      </div>
    </div>
  );
}
