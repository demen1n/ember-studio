import type { api } from '../../wailsjs/go/models';
import { ColumnList } from './ColumnList';
import { constraintIndex } from './constraintIndex';
import { EditorGrid, NameCell, RemoveCell } from './EditorGrid';
import { type ForeignKey, splitNames } from './model';

interface ForeignKeysTableProps {
  keys: ForeignKey[];
  columns: string[]; // of the table
  tables: string[]; // to refer to
  details?: api.RelationDetails;
  onChange: (keys: ForeignKey[]) => void;
}

const gridColumns = [
  { title: 'Название', width: 230 },
  { title: 'На поле' },
  { title: 'Таблица', width: 200 },
  { title: 'Поля таблицы', width: 150 },
  { title: 'ON UPDATE', width: 112 },
  { title: 'ON DELETE', width: 112 },
  { title: 'Индекс', width: 200 },
  { title: '', width: 28 },
];

const actions = ['', 'CASCADE', 'SET NULL', 'SET DEFAULT', 'NO ACTION'];

function ActionCell({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return (
    <td>
      <select
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
        }}
      >
        {actions.map((a) => (
          <option key={a} value={a}>
            {a || 'RESTRICT'}
          </option>
        ))}
      </select>
    </td>
  );
}

// ForeignKeysTable edits the foreign keys of the table.
export function ForeignKeysTable(props: ForeignKeysTableProps) {
  const { keys, columns, tables, details, onChange } = props;
  const patch = (i: number, p: Partial<ForeignKey>) => {
    onChange(keys.map((o, j) => (j === i ? { ...o, ...p } : o)));
  };
  return (
    <EditorGrid columns={gridColumns}>
      {keys.map((k, i) => {
        const index = constraintIndex(details, 'FOREIGN KEY', k.name, k.columns);
        return (
          <tr key={i}>
            <NameCell
              value={k.name}
              onChange={(name) => {
                patch(i, { name });
              }}
            />
            <td>
              <ColumnList
                value={k.columns}
                options={columns}
                onChange={(cols) => {
                  patch(i, { columns: cols });
                }}
              />
            </td>
            <td>
              <select
                value={k.refTable}
                title={k.refTable}
                onChange={(e) => {
                  patch(i, { refTable: e.target.value });
                }}
              >
                <option value="">Таблица…</option>
                {!tables.includes(k.refTable) && k.refTable && (
                  <option value={k.refTable}>{k.refTable}</option>
                )}
                {tables.map((t) => (
                  <option key={t} value={t}>
                    {t}
                  </option>
                ))}
              </select>
            </td>
            <td>
              <input
                placeholder="Первичный ключ"
                title="Через запятую; пусто — первичный ключ таблицы"
                value={(k.refColumns ?? []).join(', ')}
                onChange={(e) => {
                  patch(i, { refColumns: splitNames(e.target.value.toUpperCase()) });
                }}
              />
            </td>
            <ActionCell
              value={k.onUpdate}
              onChange={(onUpdate) => {
                patch(i, { onUpdate });
              }}
            />
            <ActionCell
              value={k.onDelete}
              onChange={(onDelete) => {
                patch(i, { onDelete });
              }}
            />
            <td className="text muted" title={index?.name}>
              {index?.name}
            </td>
            <RemoveCell
              title="Удалить внешний ключ"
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
