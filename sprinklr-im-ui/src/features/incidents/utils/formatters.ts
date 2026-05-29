export function severityBadgeColor(severity: string): string {
  switch (severity?.toUpperCase()) {
    case "SEV0":
    case "SEV1":
      return "red";
    case "SEV2":
      return "orange";
    case "SEV3":
      return "green";
    case "SEV4":
      return "blue";
    default:
      return "blue";
  }
}
