type EmptyStateProps = {
  message: string;
};

export default function EmptyState({ message }: EmptyStateProps) {
  return (
    <div style={{ padding: "16px", color: "#666" }}>
      {message}
    </div>
  );
}