import { IncidentSeverity } from "../../types/incident";
import { useCSOForm } from "../../features/incident-form/hooks/useCSOForm";
import MultiSelect from "../../features/incident-form/components/MultiSelect";
import PeoplePicker from "../common/PeoplePicker";
import type { PeoplePickerUser } from "../../types/peoplePicker";
import "./CSOFormExtended.css";

export default function CSOFormExtended() {
  const {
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
    setCustomerSelections,
    impactedEnvs,
    setImpactedEnvs,
    regions,
    setRegions,
    sources,
    setSources,
    components,
    setComponents,
    attachmentFiles,
    handleFileChange,
    handleDrop,
    handleSubmit,
    serviceOptions,
    teamOptions,
    customerOptions,
    extendedCustomerOptions,
    existingBridges,
    stakeholderOptions,
    solutionOptions,
    causeOptions,
    environmentOptions,
    regionOptions,
    sourceOptions,
    componentOptions,
  } = useCSOForm();

  return (
    <form className="cso-form" onSubmit={handleSubmit}>
      <section className="cso-card">
        <h2>Incident Details</h2>
        <label>
          Title *
          <input
            value={form.title}
            onChange={(event) => updateField("title", event.target.value)}
            placeholder="Brief, descriptive incident title..."
          />
        </label>

        <label>
          Description
          <textarea
            value={form.description}
            onChange={(event) => updateField("description", event.target.value)}
            placeholder="Describe the incident, impact, and initial assessment..."
          />
        </label>

        <div className="cso-grid-two">
          <label>
            Severity *
            <select
              value={form.severity}
              onChange={(event) =>
                updateField("severity", event.target.value as IncidentSeverity)
              }
            >
              <option value="SEV1">SEV1 - Critical</option>
              <option value="SEV2">SEV2 - High</option>
              <option value="SEV3">SEV3 - Medium</option>
              <option value="SEV4">SEV4 - Low</option>
            </select>
          </label>

          <label>
            Time to Detect (Date & Time)
            <input
              type="datetime-local"
              step={1}
              value={form.timeToDetect}
              onChange={(event) => updateField("timeToDetect", event.target.value)}
            />
          </label>
        </div>
      </section>

      <section className="cso-card">
        <h2>Affected Service & Team</h2>
        <div className="cso-grid-two">
          <label>
            Service *
            <select
              value={form.service}
              onChange={(event) => updateField("service", event.target.value)}
            >
              <option value="">Select affected service...</option>
              {serviceOptions.map((service) => (
                <option key={service} value={service}>
                  {service}
                </option>
              ))}
            </select>
          </label>

          <label>
            Team *
            <select
              value={form.team}
              onChange={(event) => updateField("team", event.target.value)}
            >
              <option value="">Select owning/on-call team...</option>
              {teamOptions.map((team) => (
                <option key={team} value={team}>
                  {team}
                </option>
              ))}
            </select>
          </label>
        </div>
      </section>

      <section className="cso-card">
        <h2>Bridge & Customer</h2>
        <div className="cso-grid-two">
          <label>
            Bridge Option
            <select
              value={form.bridgeMode}
              onChange={(e) => {
                updateField("bridgeMode", e.target.value as "none" | "create" | "existing");
                updateField("bridgeId", "");
              }}
            >
              <option value="none">No bridge</option>
              <option value="create">Create new bridge</option>
              <option value="existing">Use existing bridge</option>
            </select>
          </label>
          {form.bridgeMode === "existing" && (
            <label>
              Existing Bridge
              <select
                value={form.bridgeId}
                onChange={(e) => updateField("bridgeId", e.target.value)}
              >
                <option value="">Select bridge...</option>
                {existingBridges.map((bridge) => (
                  <option key={bridge.id} value={bridge.id}>
                    {bridge.name} ({bridge.id})
                  </option>
                ))}
              </select>
            </label>
          )}

          <label>
            Affected Customer
            <select
              value={form.customer}
              onChange={(event) => updateField("customer", event.target.value)}
            >
              <option value="">Select affected customer...</option>
              {customerOptions.map((customer) => (
                <option key={customer} value={customer}>
                  {customer}
                </option>
              ))}
            </select>
          </label>
        </div>
      </section>

      <section className="cso-card">
        <h2>Stakeholders</h2>
        <div className="cso-grid-two">
          <label>
            Stakeholders
            <select
              value={form.stakeholders}
              onChange={(event) => updateField("stakeholders", event.target.value)}
            >
              <option value="">Add people...</option>
              {stakeholderOptions.map((stakeholder) => (
                <option key={stakeholder} value={stakeholder}>
                  {stakeholder}
                </option>
              ))}
            </select>
          </label>
        </div>
      </section>

      <section className="cso-card">
        <h2>USEFUL LINKS</h2>
        <div className="cso-grid-two">
          <label>
            Useful Links
            <div className="url-list">
              {form.importantUrls.map((url, index) => (
                <div key={index} className="url-row">
                  <input
                    value={url}
                    placeholder="https://..."
                    onChange={(e) => {
                      const updated = [...form.importantUrls];
                      updated[index] = e.target.value;
                      updateField("importantUrls", updated);
                    }}
                  />
                  <button
                    type="button"
                    className="cso-btn-muted"
                    onClick={() =>
                      updateField(
                        "importantUrls",
                        form.importantUrls.filter((_, i) => i !== index)
                      )
                    }
                  >
                    Remove
                  </button>
                </div>
              ))}
              <button
                type="button"
                className="cso-btn-muted"
                onClick={() => updateField("importantUrls", [...form.importantUrls, ""])}
              >
                + Add Link
              </button>
            </div>
          </label>
        </div>
      </section>

      <section className="cso-card cso-details-card">
        <div className="table-header">
          <h2>Extended Incident Details</h2>
          <div className="action-row">
            <button className="topbar-button primary" type="button">Save Draft</button>
          </div>
        </div>

        <div className="details-grid">
          <div className="detail-field">
            <label>Assignee</label>
            <PeoplePicker
              value={assignee ? { id: "", displayName: assignee, email: assignee } : null}
              onChange={(user: PeoplePickerUser | null) => setAssignee(user?.displayName ?? "")}
              placeholder="Assign to"
            />
          </div>
          <MultiSelect
            label="Functional Solution"
            options={solutionOptions}
            values={functionalSolution}
            onChange={setFunctionalSolution}
            placeholder="Select functional solutions"
          />
          <MultiSelect
            label="Cause"
            options={causeOptions}
            values={cause}
            onChange={setCause}
            placeholder="Select causes"
          />
          <div className="detail-field">
            <MultiSelect
              label="Customer/s"
              options={extendedCustomerOptions}
              values={customerSelections}
              onChange={setCustomerSelections}
              placeholder="Select customers"
            />
            <div className="helper-text">Select multiple or choose No customer impact.</div>
          </div>
          <MultiSelect
            label="Impacted Environment/s"
            options={environmentOptions}
            values={impactedEnvs}
            onChange={setImpactedEnvs}
            placeholder="Select environments"
          />
          <MultiSelect
            label="Region"
            options={regionOptions}
            values={regions}
            onChange={setRegions}
            placeholder="Select regions"
          />
          <MultiSelect
            label="Source of Request"
            options={sourceOptions}
            values={sources}
            onChange={setSources}
            placeholder="Select sources"
          />
          <MultiSelect
            label="Components"
            options={componentOptions}
            values={components}
            onChange={setComponents}
            placeholder="Select components"
          />
        </div>
        <div className="attachments-grid">
          <div>
            <label>Attachments</label>
            <div
              className="cso-attachment-dropzone"
              onDrop={handleDrop}
              onDragOver={(event) => event.preventDefault()}
            >
              <strong>Drag & drop files</strong>
              <span className="muted-text">or browse to upload multiple files</span>
              <input type="file" multiple onChange={handleFileChange} />
            </div>
            {attachmentFiles.length ? (
              <ul className="file-list">
                {attachmentFiles.map((file, index) => (
                  <li key={`${file.name}-${index}`}>{file.name}</li>
                ))}
              </ul>
            ) : (
              <div className="muted-text">No files attached yet.</div>
            )}
          </div>
        </div>
      </section>

      {success ? <p className="cso-feedback cso-feedback-success">{success}</p> : null}

      <footer className="cso-actions">
        <button className="cso-btn-muted" type="button">Dismiss</button>
        <button className="cso-btn-primary" type="submit" disabled={isSaving}>
          {isSaving ? "Creating..." : "Create Incident"}
        </button>
      </footer>
    </form>
  );
}
