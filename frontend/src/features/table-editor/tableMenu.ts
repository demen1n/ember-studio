import type { MenuItem } from '../../shared/ContextMenu';
import type { TableAction } from './actions';

interface TableMenu {
  name: string;
  busy: boolean;
  edited: boolean; // edits of the table or its rows are not saved
  onAction: (a: TableAction) => void;
  onDrop: () => void;
}

const actions: [TableAction, string][] = [
  ['triggersOff', 'Отключить триггеры…'],
  ['triggersOn', 'Включить триггеры…'],
  ['indicesOff', 'Отключить индексы…'],
  ['indicesOn', 'Включить индексы…'],
  ['clear', 'Очистить таблицу…'],
];

// tableMenu is the menu of the table in its editor. Its actions wait for the
// edits: after them the table is read again.
export function tableMenu({ name, busy, edited, onAction, onDrop }: TableMenu): MenuItem[] {
  return [
    ...actions.map(([action, label]): MenuItem => ({
      label,
      hint: edited ? 'есть правки' : undefined,
      disabled: busy || edited,
      divider: action === 'indicesOff' || action === 'clear',
      danger: action === 'clear',
      onClick: () => {
        onAction(action);
      },
    })),
    { label: `Удалить таблицу ${name}…`, danger: true, disabled: busy, onClick: onDrop },
  ];
}
