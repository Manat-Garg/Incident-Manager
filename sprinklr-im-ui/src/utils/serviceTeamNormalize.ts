import { SelectOption } from "../../features/incident-form/hooks/useFormOptions";

const serviceKeyToLabel = new Map<string, string>();
const serviceLabelToKey = new Map<string, string>();
const teamKeyToLabel = new Map<string, string>();
const teamLabelToKey = new Map<string, string>();

let serviceOptionsLoaded: SelectOption[] = [];
let teamOptionsLoaded: SelectOption[] = [];

export function setServiceOptions(options: SelectOption[]): void {
  serviceOptionsLoaded = options;
  serviceKeyToLabel.clear();
  serviceLabelToKey.clear();
  for (const opt of options) {
    serviceKeyToLabel.set(opt.key, opt.label);
    serviceLabelToKey.set(opt.label, opt.key);
  }
}

export function setTeamOptions(options: SelectOption[]): void {
  teamOptionsLoaded = options;
  teamKeyToLabel.clear();
  teamLabelToKey.clear();
  for (const opt of options) {
    teamKeyToLabel.set(opt.key, opt.label);
    teamLabelToKey.set(opt.label, opt.key);
  }
}

export function getServiceLabel(value: string): string {
  if (!value) return value;
  if (serviceKeyToLabel.has(value)) {
    return serviceKeyToLabel.get(value)!;
  }
  if (serviceLabelToKey.has(value)) {
    return value;
  }
  return value;
}

export function getTeamLabel(value: string): string {
  if (!value) return value;
  if (teamKeyToLabel.has(value)) {
    return teamKeyToLabel.get(value)!;
  }
  if (teamLabelToKey.has(value)) {
    return value;
  }
  return value;
}

export function normalizeServiceValue(value: string): string {
  if (!value) return value;
  if (serviceKeyToLabel.has(value)) {
    return value;
  }
  if (serviceLabelToKey.has(value)) {
    return serviceLabelToKey.get(value)!;
  }
  return value;
}

export function normalizeTeamValue(value: string): string {
  if (!value) return value;
  if (teamKeyToLabel.has(value)) {
    return value;
  }
  if (teamLabelToKey.has(value)) {
    return teamLabelToKey.get(value)!;
  }
  return value;
}
