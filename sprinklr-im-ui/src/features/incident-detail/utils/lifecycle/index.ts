export * from "./calculations";
export * from "../workflow";

export function severityTone(severity: string): "red" | "orange" | "green" | "blue" {
  const s = severity?.toUpperCase();
  if (s === "SEV1") return "red";
  if (s === "SEV2") return "orange";
  if (s === "SEV3") return "green";
  return "blue";
}
