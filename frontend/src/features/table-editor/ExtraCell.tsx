import type { api } from '../../wailsjs/go/models';
import type { Target } from './columnView';
import type { ExtraColumn } from './extraColumns';
import { collations, type Column } from './model';
import { PickCell } from './PickCell';
import { isText } from './typeInput';

interface ExtraCellProps {
  id: ExtraColumn;
  c: Column;
  info: api.TableEditorInfo;
  targets: Target[] | undefined;
  selected: boolean;
  onChange: (p: Partial<Column>) => void;
  onOpenTable: (name: string) => void;
}

// ExtraCell is a cell of a column shown on demand.
export function ExtraCell({ id, c, info, targets, selected, ...on }: ExtraCellProps) {
  // The text type of a domain is changed in the domain.
  const own = c.computed === '' && c.domain === '' && isText(c.type);
  switch (id) {
    case 'charset':
      return (
        <td className="type">
          <PickCell
            open={selected && own}
            label="Charset"
            value={c.type.charset}
            options={info.charsets.map((s) => s.name)}
            onChange={(charset) => {
              on.onChange({ type: { ...c.type, charset }, collation: '' });
            }}
          />
        </td>
      );
    case 'collate':
      return (
        <td className="type">
          <PickCell
            open={selected && own}
            label="Collate"
            value={c.collation}
            options={collations(info, c.type)}
            onChange={(collation) => {
              on.onChange({ collation });
            }}
          />
        </td>
      );
    case 'computed':
      return (
        <td className="type">
          {c.computed && (
            <input
              value={c.computed}
              title={c.computed}
              spellCheck={false}
              onChange={(e) => {
                on.onChange({ computed: e.target.value });
              }}
            />
          )}
        </td>
      );
    case 'target':
      return (
        <td className="type">
          {targets?.map((t) => (
            <button
              key={t.key}
              type="button"
              className="link"
              title={`Открыть таблицу ${t.table} (${t.key})`}
              onClick={() => {
                on.onOpenTable(t.table);
              }}
            >
              {t.table}
              {t.column && `.${t.column}`}
            </button>
          ))}
        </td>
      );
  }
}
