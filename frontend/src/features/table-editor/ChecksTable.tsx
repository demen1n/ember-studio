import { EditorGrid, NameCell, RemoveCell } from './EditorGrid';
import type { Check } from './model';

interface ChecksTableProps {
  checks: Check[];
  onChange: (checks: Check[]) => void;
}

const gridColumns = [
  { title: 'Название', width: 260 },
  { title: 'Условие CHECK' },
  { title: '', width: 28 },
];

// ChecksTable edits the CHECK constraints: a name and a condition.
export function ChecksTable({ checks, onChange }: ChecksTableProps) {
  const set = (i: number, c: Check) => {
    onChange(checks.map((o, j) => (j === i ? c : o)));
  };
  return (
    <EditorGrid columns={gridColumns}>
      {checks.map((c, i) => (
        <tr key={i}>
          <NameCell
            value={c.name}
            onChange={(name) => {
              set(i, { ...c, name });
            }}
          />
          <td>
            <textarea
              rows={Math.min(6, c.condition.split('\n').length)}
              value={c.condition}
              onChange={(e) => {
                set(i, { ...c, condition: e.target.value });
              }}
            />
          </td>
          <RemoveCell
            title="Удалить проверку"
            onRemove={() => {
              onChange(checks.filter((_, j) => j !== i));
            }}
          />
        </tr>
      ))}
    </EditorGrid>
  );
}
