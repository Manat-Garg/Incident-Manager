type StatusPillProps = {
  status: string;
};

export default function StatusPill({ status }: StatusPillProps) {
  return (
    <span className="status-pill">
      <span className={`status-dot ${status.toLowerCase()}`} />
      {status}
    </span>
  );
}
