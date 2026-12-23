import type { ReactNode } from 'react';
import { useScale } from '../../app/scale';
import { Icon } from '../../shared/Icon';

export interface GridColumn {
  title: string;
  width?: number; // the columns without a width share the rest
}

interface EditorGridProps {
  columns: GridColumn[];
  children: ReactNode; // table rows
}

const flexible = 180;

// EditorGrid is a table with inputs in its cells.
export function EditorGrid({ columns, children }: EditorGridProps) {
  const scale = useScale();
  const minWidth = columns.reduce((sum, c) => sum + (c.width ?? flexible), 0);
  return (
    <table className="te-grid" style={{ minWidth: minWidth * scale }}>
      <colgroup>
        {columns.map((c, i) => (
          <col key={i} style={{ width: c.width && c.width * scale }} />
        ))}
      </colgroup>
      <thead>
        <tr>
          {columns.map((c, i) => (
            <th key={i} title={c.title}>
              {c.title}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>{children}</tbody>
    </table>
  );
}

interface NameCellProps {
  value: string;
  placeholder?: string;
  onChange: (name: string) => void;
}

// NameCell edits an identifier. An empty name of a constraint lets the
// server choose one.
export function NameCell({ value, placeholder = 'имя (авто)', onChange }: NameCellProps) {
  return (
    <td>
      <input
        placeholder={placeholder}
        value={value}
        title={value}
        onChange={(e) => {
          onChange(e.target.value.toUpperCase());
        }}
      />
    </td>
  );
}

export function RemoveCell({ title, onRemove }: { title: string; onRemove: () => void }) {
  return (
    <td>
      <button type="button" className="icon" title={title} onClick={onRemove}>
        <Icon name="close" size={14} />
      </button>
    </td>
  );
}
