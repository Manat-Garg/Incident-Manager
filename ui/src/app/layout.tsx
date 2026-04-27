type LayoutProps = {
  children: React.ReactNode;
};

export default function Layout({ children }: LayoutProps) {
  return (
    <div style={{ padding: "16px" }}>
      {children}
    </div>
  );
}
``