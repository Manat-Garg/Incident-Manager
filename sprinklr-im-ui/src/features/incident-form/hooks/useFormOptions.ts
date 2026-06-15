import { useEffect, useState, useRef } from "react";
import { getFormOptions, getServices } from "../../../api/endpoints/formOptions";
import {
  serviceOptions as fallbackServiceOptions,
  teamOptions as fallbackTeamOptions,
  customerOptions as fallbackCustomerOptions,
  extendedCustomerOptions as fallbackExtendedCustomerOptions,
  existingBridges as fallbackExistingBridges,
  stakeholderOptions as fallbackStakeholderOptions,
  solutionOptions as fallbackSolutionOptions,
  causeOptions as fallbackCauseOptions,
  environmentOptions as fallbackEnvironmentOptions,
  regionOptions as fallbackRegionOptions,
  sourceOptions as fallbackSourceOptions,
  componentOptions as fallbackComponentOptions,
} from "../constants/formOptions";
import { setServiceOptions, setTeamOptions } from "../../../utils/serviceTeamNormalize";

export interface SelectOption {
  key: string;
  label: string;
}

export interface FormOptions {
  serviceOptions: SelectOption[];
  teamOptions: SelectOption[];
  severityOptions: SelectOption[];
  customerOptions: SelectOption[];
  extendedCustomerOptions: SelectOption[];
  existingBridges: Array<{ id: string; name: string }>;
  stakeholderOptions: SelectOption[];
  solutionOptions: SelectOption[];
  causeOptions: SelectOption[];
  environmentOptions: SelectOption[];
  regionOptions: SelectOption[];
  sourceOptions: SelectOption[];
  componentOptions: SelectOption[];
  impactOptions: SelectOption[];
  classificationOptions: SelectOption[];
  isLoading: boolean;
  error: Error | null;
}

function toSelectOptions(entries: { key: string; label: string }[] | undefined): SelectOption[] {
  return entries?.map((e) => ({ key: e.key, label: e.label })) ?? [];
}

const fallbackSeverityOptions: SelectOption[] = [
  { key: "SEV0", label: "SEV0 - Critical" },
  { key: "SEV1", label: "SEV1 - High" },
  { key: "SEV2", label: "SEV2 - Medium" },
  { key: "SEV3", label: "SEV3 - Low" },
];

const initialOptions: FormOptions = {
  serviceOptions: fallbackServiceOptions.map((v) => ({ key: v, label: v })),
  teamOptions: fallbackTeamOptions.map((v) => ({ key: v, label: v })),
  severityOptions: fallbackSeverityOptions,
  customerOptions: fallbackCustomerOptions.map((v) => ({ key: v, label: v })),
  extendedCustomerOptions: fallbackExtendedCustomerOptions.map((v) => ({ key: v, label: v })),
  existingBridges: fallbackExistingBridges,
  stakeholderOptions: fallbackStakeholderOptions.map((v) => ({ key: v, label: v })),
  solutionOptions: fallbackSolutionOptions.map((v) => ({ key: v, label: v })),
  causeOptions: fallbackCauseOptions.map((v) => ({ key: v, label: v })),
  environmentOptions: fallbackEnvironmentOptions.map((v) => ({ key: v, label: v })),
  regionOptions: fallbackRegionOptions.map((v) => ({ key: v, label: v })),
  sourceOptions: fallbackSourceOptions.map((v) => ({ key: v, label: v })),
  componentOptions: fallbackComponentOptions.map((v) => ({ key: v, label: v })),
  impactOptions: [
    { key: "completely_unavailable", label: "Completely Unavailable" },
    { key: "performance_degradation", label: "Performance Degradation" },
    { key: "intermittent_impact", label: "Intermittent Impact" },
  ],
  classificationOptions: [
    { key: "in_scope_critical", label: "In-Scope (Critical)" },
    { key: "out_of_scope_non_critical", label: "Out of Scope (Non-Critical)" },
  ],
  isLoading: true,
  error: null,
};

let cachedOptions: FormOptions | null = null;
let loadPromise: Promise<FormOptions> | null = null;

async function loadOptions(): Promise<FormOptions> {
  if (cachedOptions) return cachedOptions;
  if (loadPromise) return loadPromise;

  loadPromise = (async () => {
    try {
      const [formData, servicesData] = await Promise.allSettled([
        getFormOptions(),
        getServices(),
      ]);

      const data = formData.status === "fulfilled" ? formData.value : null;
      const services = servicesData.status === "fulfilled" ? servicesData.value : [];

      const serviceOpts = services.map((s) => ({ key: s, label: s }));
      const teamOpts = toSelectOptions(data?.teams?.values);
      const severityOpts = toSelectOptions(data?.severities?.values);
      const customerOpts = toSelectOptions(data?.customers?.values);
      const environmentOpts = toSelectOptions(data?.environments?.values);
      const regionOpts = toSelectOptions(data?.regions?.values);
      const sourceOpts = toSelectOptions(data?.sources?.values);
      const causeOpts = toSelectOptions(data?.causes?.values);
      const solutionOpts = toSelectOptions(data?.solutions?.values);
      const componentOpts = toSelectOptions(data?.components?.values);
      const stakeholderOpts = toSelectOptions(data?.stakeholders?.values);
      const impactOpts = toSelectOptions(data?.impacts?.values);
      const classificationOpts = toSelectOptions(data?.classifications?.values);

      cachedOptions = {
        serviceOptions: serviceOpts.length ? serviceOpts : initialOptions.serviceOptions,
        teamOptions: teamOpts.length ? teamOpts : initialOptions.teamOptions,
        severityOptions: severityOpts.length ? severityOpts : initialOptions.severityOptions,
        customerOptions: customerOpts.length ? customerOpts : initialOptions.customerOptions,
        extendedCustomerOptions: customerOpts.length
          ? [{ key: "no_customer_impact", label: "No customer impact" }, ...customerOpts]
          : initialOptions.extendedCustomerOptions,
        existingBridges: fallbackExistingBridges,
        stakeholderOptions: stakeholderOpts.length ? stakeholderOpts : initialOptions.stakeholderOptions,
        solutionOptions: solutionOpts.length ? solutionOpts : initialOptions.solutionOptions,
        causeOptions: causeOpts.length ? causeOpts : initialOptions.causeOptions,
        environmentOptions: environmentOpts.length ? environmentOpts : initialOptions.environmentOptions,
        regionOptions: regionOpts.length ? regionOpts : initialOptions.regionOptions,
        sourceOptions: sourceOpts.length ? sourceOpts : initialOptions.sourceOptions,
        componentOptions: componentOpts.length ? componentOpts : initialOptions.componentOptions,
        impactOptions: impactOpts.length ? impactOpts : initialOptions.impactOptions,
        classificationOptions: classificationOpts.length ? classificationOpts : initialOptions.classificationOptions,
        isLoading: false,
        error: null,
      };

      setServiceOptions(cachedOptions.serviceOptions);
      setTeamOptions(cachedOptions.teamOptions);
    } catch (err) {
      // eslint-disable-next-line no-console
      console.error("[useFormOptions] Failed to load form options from API, using mocks:", err);

      cachedOptions = {
        ...initialOptions,
        isLoading: false,
        error: err instanceof Error ? err : new Error(String(err)),
      };
    }

    return cachedOptions!;
  })();

  try {
    return await loadPromise!;
  } catch (err) {
    // eslint-disable-next-line no-console
    console.error("[useFormOptions] Failed to load form options:", err);
    cachedOptions = {
      ...initialOptions,
      isLoading: false,
      error: err instanceof Error ? err : new Error(String(err)),
    };
    return cachedOptions;
  } finally {
    loadPromise = null;
  }
}

export function useFormOptions(): FormOptions {
  const [options, setOptions] = useState<FormOptions>(cachedOptions ?? initialOptions);
  const initialized = useRef(false);

  useEffect(() => {
    if (initialized.current) return;
    initialized.current = true;

    loadOptions().then(setOptions);
  }, []);

  return options;
}
