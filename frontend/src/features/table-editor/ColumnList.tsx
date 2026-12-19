import { Icon } from '../../shared/Icon';
interface ColumnListProps {
  value: string[] | null;
  options: string[]; // columns to choose from
  onChange: (cols: string[]) => void;
}

// ColumnList edits an ordered list of columns: chips and a picker.
export function ColumnList({ value, options, onChange }: ColumnListProps) {
  const cols = value ?? [];
  const rest = options.filter((o) => !cols.includes(o));
  return (
    <span className="chips">
      {cols.map((c) => (
        <span key={c} className={`chip ${options.includes(c) ? '' : 'missing'}`}>
          {c}
          <button
            type="button"
            className="icon"
            title="Убрать"
            onClick={() => {
              onChange(cols.filter((x) => x !== c));
            }}
          >
            <Icon name="close" size={14} />
          </button>
        </span>
      ))}
      {rest.length > 0 && (
        <select
          value=""
          onChange={(e) => {
            onChange([...cols, e.target.value]);
          }}
        >
          <option value="">+</option>
          {rest.map((o) => (
            <option key={o} value={o}>
              {o}
            </option>
          ))}
        </select>
      )}
    </span>
  );
}
