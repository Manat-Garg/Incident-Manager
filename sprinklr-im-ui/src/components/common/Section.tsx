type SectionProps = {
  title: string;
  children: React.ReactNode;
};

export default function Section({ title, children }: SectionProps) {
  return (
    <section style={{ marginBottom: "24px" }}>
      <h3>{title}</h3>
      <div>{children}</div>
    </section>
  );
}