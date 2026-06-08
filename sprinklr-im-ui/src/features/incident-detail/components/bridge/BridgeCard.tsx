import { useState } from "react";
// NOTE: Bridge feature is NOT IMPLEMENTED. This component is placeholder
// and should be IGNORED during review until the bridge workflow is wired end-to-end.
import { Bridge } from "../../../../types/bridge";
import DetailLink from "../../../../components/shared/DetailLink";

type BridgeCardProps = {
  bridge: Bridge;
  isActive?: boolean;
  onJoin?: (bridge: Bridge) => void;
};

export default function BridgeCard({ bridge, isActive = false, onJoin }: BridgeCardProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    if (!bridge.url) return;
    try {
      await navigator.clipboard.writeText(bridge.url);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // silently fail
    }
  };

  const statusLabel = bridge.active ? "Active" : "Ended";
  const statusClass = bridge.active ? "value-green" : "value-orange";

  return (
    <div className={`bridge-card ${isActive ? "bridge-card-active" : ""}`}>
      <div className="bridge-card-header">
        <span className="bridge-card-title">{bridge.title}</span>
        <span className={`integration-field-value ${statusClass}`}>{statusLabel}</span>
      </div>

      <div className="bridge-card-body">
        <div className="integration-field">
          <span className="integration-field-label">Link</span>
          <DetailLink href={bridge.url} label="Bridge" fallback="No link available" />
        </div>

        <div className="integration-field-row">
          <div className="integration-field">
            <span className="integration-field-label">Started</span>
            <span className="integration-field-value">
              {new Date(bridge.startedAt).toLocaleString()}
            </span>
          </div>
          {bridge.endedAt ? (
            <div className="integration-field">
              <span className="integration-field-label">Ended</span>
              <span className="integration-field-value">
                {new Date(bridge.endedAt).toLocaleString()}
              </span>
            </div>
          ) : null}
        </div>
      </div>

      <div className="integration-card-actions">
        {bridge.active && onJoin ? (
          <button className="topbar-button" type="button" onClick={() => onJoin(bridge)}>
            Join
          </button>
        ) : null}
        <button className="topbar-button ghost" type="button" onClick={handleCopy}>
          {copied ? "Copied!" : "Copy Link"}
        </button>
      </div>
    </div>
  );
}
