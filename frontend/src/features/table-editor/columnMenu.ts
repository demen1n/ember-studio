import type { MenuItem } from '../../shared/ContextMenu';
import { columnDefinition } from './columnView';
import { keysWith } from './foreignKey';
import { type Column, type Index, type Table, uniqueName } from './model';

export interface ColumnMenuActions {
  table: Table;
  column: Column | undefined;
  onAdd: () => void;
  onRemove: () => void;
  onForeignKey: (column: string) => void;
  onIndex: (column: string) => void;
  onOpenTable: (name: string) => void;
}

// newIndex is an index on one column, named after it.
export function newIndex(t: Table, column: string): Index {
  const taken = (t.indices ?? []).map((x) => x.name);
  const name = `IX_${t.name}_${column}`;
  return {
    name: taken.includes(name) ? uniqueName(`${name}_`, taken) : name,
    unique: false,
    descending: false,
    active: true,
    columns: [column],
    expression: '',
    condition: '',
    description: '',
  };
}

// columnMenu is the context menu of a column in the grid.
export function columnMenu(m: ColumnMenuActions): MenuItem[] {
  const { table, column: c } = m;
  const targets = c ? [...new Set(keysWith(table, c.name).map((k) => k.refTable))] : [];
  return [
    { label: 'Добавить столбец после', hint: 'Insert', onClick: m.onAdd },
    {
      label: 'Копировать определение',
      disabled: !c,
      onClick: () => {
        if (c) void navigator.clipboard.writeText(columnDefinition(c));
      },
    },
    {
      label: 'Создать внешний ключ…',
      divider: true,
      disabled: !c || c.computed !== '' || c.type.name === 'BLOB',
      onClick: () => {
        if (c) m.onForeignKey(c.name);
      },
    },
    ...targets
      .filter((t) => t !== '' && t !== table.name)
      .map((t): MenuItem => ({
        label: `Перейти к ${t}`,
        onClick: () => {
          m.onOpenTable(t);
        },
      })),
    {
      label: 'Создать индекс',
      disabled: !c || c.computed !== '' || c.type.name === 'BLOB',
      onClick: () => {
        if (c) m.onIndex(c.name);
      },
    },
    {
      label: 'Удалить столбец',
      hint: 'Ctrl+Del',
      danger: true,
      divider: true,
      onClick: m.onRemove,
    },
  ];
}
