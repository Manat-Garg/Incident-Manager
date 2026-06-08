type HeaderQuickLinksProps = {
  jiraUrl?: string;
  bridgeUrl?: string;
};

export default function HeaderQuickLinks({ jiraUrl, bridgeUrl }: HeaderQuickLinksProps) {
  const hasJira = Boolean(jiraUrl);
  const hasBridge = Boolean(bridgeUrl);

  if (!hasJira && !hasBridge) return null;

  return (
    <div className="quick-links" role="toolbar" aria-label="Quick links and actions">
      {hasJira && (
        <a
          className="quick-links-action"
          href={jiraUrl}
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Open Jira ticket"
        >
          Open Jira
        </a>
      )}
      {hasBridge && (
        <a
          className="quick-links-action"
          href={bridgeUrl}
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Join bridge meeting"
        >
          Join Bridge
        </a>
      )}
    </div>
  );
}
