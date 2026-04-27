type RCAPageExtendedProps = {
  onGenerate: () => void;
};

export default function RCAPageExtended({ onGenerate }: RCAPageExtendedProps) {
  return (
    <div>
      <h3>Root Cause Analysis</h3>
      <button onClick={onGenerate}>Generate RCA</button>
    </div>
  );
}
``