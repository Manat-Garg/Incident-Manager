export function severityBadgeColor(severity: string): string {
  switch (severity?.toUpperCase()) {
    case "SEV0":
    case "P0":
    case "CRITICAL":
      return "red";
    case "SEV1":
    case "P1":
    case "HIGH":
      return "orange";
    case "SEV2":
    case "P2":
    case "MEDIUM":
      return "green";
    case "SEV3":
    case "P3":
    case "LOW":
      return "blue";
    default:
      return "blue";
  }
}
