import { useEffect, useState, useRef } from "react";
import { getServices } from "../../../api/endpoints/services";
import { getTeams } from "../../../api/endpoints/teams";
import { getCustomers } from "../../../api/endpoints/customers";
import { getEnvironments } from "../../../api/endpoints/environments";
import { getRegions } from "../../../api/endpoints/regions";
import { getSources } from "../../../api/endpoints/sources";
import { getCauses } from "../../../api/endpoints/causes";
import { getSolutions } from "../../../api/endpoints/solutions";
import { getComponents } from "../../../api/endpoints/components";
import { getBridges } from "../../../api/endpoints/bridges";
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

export interface FormOptions {
  serviceOptions: string[];
  teamOptions: string[];
  customerOptions: string[];
  extendedCustomerOptions: string[];
  existingBridges: Array<{ id: string; name: string }>;
  stakeholderOptions: string[];
  solutionOptions: string[];
  causeOptions: string[];
  environmentOptions: string[];
  regionOptions: string[];
  sourceOptions: string[];
  componentOptions: string[];
  isLoading: boolean;
  error: Error | null;
}

const initialOptions: FormOptions = {
  serviceOptions: fallbackServiceOptions,
  teamOptions: fallbackTeamOptions,
  customerOptions: fallbackCustomerOptions,
  extendedCustomerOptions: fallbackExtendedCustomerOptions,
  existingBridges: fallbackExistingBridges,
  stakeholderOptions: fallbackStakeholderOptions,
  solutionOptions: fallbackSolutionOptions,
  causeOptions: fallbackCauseOptions,
  environmentOptions: fallbackEnvironmentOptions,
  regionOptions: fallbackRegionOptions,
  sourceOptions: fallbackSourceOptions,
  componentOptions: fallbackComponentOptions,
  isLoading: true,
  error: null,
};

let cachedOptions: FormOptions | null = null;
let loadPromise: Promise<FormOptions> | null = null;

async function loadOption<T>(
  loader: () => Promise<T>,
  fallback: T,
  label: string
): Promise<{ value: T; error: Error | null }> {
  try {
    const value = await loader();
    return { value, error: null };
  } catch (err) {
    // eslint-disable-next-line no-console
    console.error(`[useFormOptions] Failed to load ${label}:`, err);
    return {
      value: fallback,
      error: err instanceof Error ? err : new Error(String(err)),
    };
  }
}

async function loadOptions(): Promise<FormOptions> {
  if (cachedOptions) return cachedOptions;
  if (loadPromise) return loadPromise;

  loadPromise = (async () => {
    const [
      servicesResult,
      teamsResult,
      customersResult,
      environmentsResult,
      regionsResult,
      sourcesResult,
      causesResult,
      solutionsResult,
      componentsResult,
      bridgesResult,
    ] = await Promise.all([
      loadOption(getServices, fallbackServiceOptions, "services"),
      loadOption(getTeams, fallbackTeamOptions, "teams"),
      loadOption(getCustomers, [], "customers"),
      loadOption(getEnvironments, fallbackEnvironmentOptions, "environments"),
      loadOption(getRegions, fallbackRegionOptions, "regions"),
      loadOption(getSources, fallbackSourceOptions, "sources"),
      loadOption(getCauses, fallbackCauseOptions, "causes"),
      loadOption(getSolutions, fallbackSolutionOptions, "solutions"),
      loadOption(getComponents, fallbackComponentOptions, "components"),
      loadOption(getBridges, fallbackExistingBridges, "bridges"),
    ]);

    const services = servicesResult.value;
    const teams = teamsResult.value;
    const customers = customersResult.value;
    const environments = environmentsResult.value;
    const regions = regionsResult.value;
    const sources = sourcesResult.value;
    const causes = causesResult.value;
    const solutions = solutionsResult.value;
    const components = componentsResult.value;
    const bridges = bridgesResult.value;
    const customerNames = customers.map((c) => c.name);
    const firstError = [
      servicesResult.error,
      teamsResult.error,
      customersResult.error,
      environmentsResult.error,
      regionsResult.error,
      sourcesResult.error,
      causesResult.error,
      solutionsResult.error,
      componentsResult.error,
      bridgesResult.error,
    ].find(Boolean) ?? null;

    cachedOptions = {
      serviceOptions: services?.length ? services : fallbackServiceOptions,
      teamOptions: teams?.length ? teams : fallbackTeamOptions,
      customerOptions: customerNames?.length ? customerNames : fallbackCustomerOptions,
      extendedCustomerOptions: customerNames?.length
        ? ["No customer impact", ...customerNames]
        : fallbackExtendedCustomerOptions,
      existingBridges: bridges?.length ? bridges : fallbackExistingBridges,
      stakeholderOptions: fallbackStakeholderOptions,
      solutionOptions: solutions?.length ? solutions : fallbackSolutionOptions,
      causeOptions: causes?.length ? causes : fallbackCauseOptions,
      environmentOptions: environments?.length ? environments : fallbackEnvironmentOptions,
      regionOptions: regions?.length ? regions : fallbackRegionOptions,
      sourceOptions: sources?.length ? sources : fallbackSourceOptions,
      componentOptions: components?.length ? components : fallbackComponentOptions,
      isLoading: false,
      error: firstError,
    };

    return cachedOptions;
  })();

  try {
    return await loadPromise;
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
