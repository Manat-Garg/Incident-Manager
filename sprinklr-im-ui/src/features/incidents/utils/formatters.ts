export function severityBadgeColor(severity: string): string {
  switch (severity?.toUpperCase()) {
    case "SEV0":
    case "SEV1":
    case "P1":
    case "CRITICAL":
      return "red";
    case "SEV2":
    case "P2":
    case "HIGH":
      return "orange";
    case "SEV3":
    case "P3":
    case "MEDIUM":
      return "green";
    case "SEV4":
    case "P4":
    case "LOW":
      return "blue";
    default:
      return "blue";
  }
}
