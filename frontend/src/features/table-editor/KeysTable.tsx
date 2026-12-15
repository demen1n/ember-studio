import type { api } from '../../wailsjs/go/models';
import { ColumnList } from './ColumnList';
import { constraintIndex, type KeyKind, sortTitle } from './constraintIndex';
import { EditorGrid, NameCell, RemoveCell } from './EditorGrid';
import type { Key } from './model';

interface KeysTableProps {
  kind: KeyKind;
  keys: Key[];
  columns: string[]; // of the table
  details?: api.RelationDetails;
  onChange: (keys: Key[]) => void;
}

const gridColumns = [
  { title: 'Название', width: 260 },
  { title: 'На поле' },
  { title: 'Индекс', width: 240 },
  { title: 'Сортировка', width: 120 },
  { title: '', width: 28 },
];

// KeysTable edits the primary key or the unique keys. The index belongs to
// the server and is only shown.
export function KeysTable({ kind, keys, columns, details, onChange }: KeysTableProps) {
  const set = (i: number, k: Key) => {
    onChange(keys.map((o, j) => (j === i ? k : o)));
  };
  return (
    <EditorGrid columns={gridColumns}>
      {keys.map((k, i) => {
        const index = constraintIndex(details, kind, k.name, k.columns);
        return (
          <tr key={i}>
            <NameCell
              value={k.name}
              onChange={(name) => {
                set(i, { ...k, name });
              }}
            />
            <td>
              <ColumnList
                value={k.columns}
                options={columns}
                onChange={(cols) => {
                  set(i, { ...k, columns: cols });
                }}
              />
            </td>
            <td className="text muted" title={index?.name}>
              {index?.name}
            </td>
            <td className="muted">{index && sortTitle(index.descending)}</td>
            <RemoveCell
              title="Удалить ключ"
              onRemove={() => {
                onChange(keys.filter((_, j) => j !== i));
              }}
            />
          </tr>
        );
      })}
    </EditorGrid>
  );
}
