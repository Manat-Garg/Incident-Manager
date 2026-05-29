export type ActionItemInput = {
  description: string;
  assigned_to: string;
  due_date: string;
};

export type ActionItem = ActionItemInput & {
  jiraUrl?: string;
  status?: string;
};
