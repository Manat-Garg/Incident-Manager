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

async function loadOptions(): Promise<FormOptions> {
  if (cachedOptions) return cachedOptions;
  if (loadPromise) return loadPromise;

  loadPromise = (async () => {
    const [
      services,
      teams,
      customers,
      environments,
      regions,
      sources,
      causes,
      solutions,
      components,
      bridges,
    ] = await Promise.all([
      getServices(),
      getTeams(),
      getCustomers(),
      getEnvironments(),
      getRegions(),
      getSources(),
      getCauses(),
      getSolutions(),
      getComponents(),
      getBridges(),
    ]);

    const customerNames = customers.map((c) => c.name);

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
      error: null,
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
