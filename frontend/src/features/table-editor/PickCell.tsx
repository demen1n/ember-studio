interface PickCellProps {
  open: boolean; // the row is selected: the list is ready to choose from
  label: string;
  value: string;
  options: string[];
  onChange: (v: string) => void;
}

// PickCell is a value from a list. Only the selected row has the list
// itself: thousands of domains in every row would be slow.
export function PickCell({ open, label, value, options, onChange }: PickCellProps) {
  if (!open) return <span className="cell-text">{value}</span>;
  return (
    <select
      aria-label={label}
      value={value}
      onChange={(e) => {
        onChange(e.target.value);
      }}
    >
      <option value="" />
      {value !== '' && !options.includes(value) && <option value={value}>{value}</option>}
      {options.map((o) => (
        <option key={o} value={o}>
          {o}
        </option>
      ))}
    </select>
  );
}
