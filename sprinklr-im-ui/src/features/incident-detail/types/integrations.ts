export type JiraIntegration = {
  ticketId: string;
  ticketUrl: string;
  status: string;
  assignee: string;
  priority: string;
  syncStatus: "synced" | "pending" | "failed" | "not_linked";
};

export type RCAIntegration = {
  status: "draft" | "review" | "approved";
  isApproved: boolean;
  reviewState: string;
  approver: string | null;
  approvedAt: string | null;
};
