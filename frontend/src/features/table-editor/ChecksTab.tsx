import type { Check, Table } from './model';

interface ChecksTabProps {
  table: Table;
  onChange: (t: Table) => void;
}

// ChecksTab edits the CHECK constraints: a name and a condition.
export function ChecksTab({ table, onChange }: ChecksTabProps) {
  const list = table.checks ?? [];
  const set = (i: number, c: Check) => {
    onChange({ ...table, checks: list.map((o, j) => (j === i ? c : o)) });
  };
  return (
    <div className="te-form">
      {list.map((c, i) => (
        <div key={i} className="te-line">
          <input
            placeholder="имя (авто)"
            value={c.name}
            onChange={(e) => {
              set(i, { ...c, name: e.target.value.toUpperCase() });
            }}
          />
          <span className="muted">CHECK (</span>
          <textarea
            className="grow"
            rows={2}
            value={c.condition}
            onChange={(e) => {
              set(i, { ...c, condition: e.target.value });
            }}
          />
          <span className="muted">)</span>
          <button
            type="button"
            className="icon"
            title="Удалить"
            onClick={() => {
              onChange({ ...table, checks: list.filter((_, j) => j !== i) });
            }}
          >
            ✕
          </button>
        </div>
      ))}
      <button
        type="button"
        onClick={() => {
          onChange({ ...table, checks: [...list, { name: '', condition: '' }] });
        }}
      >
        + CHECK
      </button>
    </div>
  );
}
