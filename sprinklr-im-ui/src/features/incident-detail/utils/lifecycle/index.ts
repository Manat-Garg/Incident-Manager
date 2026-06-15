export * from "./calculations";
export * from "../workflow";

export function severityTone(severity: string): "red" | "orange" | "green" | "blue" {
  const s = severity?.toUpperCase();
  if (s === "SEV0") return "red";
  if (s === "SEV1") return "orange";
  if (s === "SEV2") return "green";
  return "blue";
}
