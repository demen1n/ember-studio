import { memo } from 'react';

import { type Column, typeText } from './model';
import { Icon } from '../../shared/Icon';

// RowHandlers are stable across renders, so that editing one row does not
// re-render the others.
export interface RowHandlers {
  select: (i: number) => void;
  rename: (i: number, name: string) => void;
  patch: (i: number, p: Partial<Column>) => void;
  remove: (i: number) => void;
  dragStart: (i: number) => void;
  dragEnd: () => void;
  drop: (i: number) => void;
}

interface ColumnRowProps {
  c: Column;
  i: number; // index in the table, not in the filtered list
  state: string; // new, changed or ""
  selected: boolean;
  dragged: boolean;
  draggable: boolean;
  h: RowHandlers;
}

export const ColumnRow = memo(function ColumnRow({
  c,
  i,
  state,
  selected,
  dragged,
  draggable,
  h,
}: ColumnRowProps) {
  const type = typeText(c);
  return (
    <tr
      className={`${state} ${selected ? 'selected' : ''} ${dragged ? 'dragged' : ''}`}
      onClick={() => {
        h.select(i);
      }}
      onDragOver={(e) => {
        if (draggable) e.preventDefault();
      }}
      onDrop={() => {
        h.drop(i);
      }}
    >
      <td
        className={draggable ? 'drag' : 'drag off'}
        draggable={draggable}
        title={
          draggable ? 'Перетащите, чтобы изменить порядок' : 'Сбросьте поиск, чтобы менять порядок'
        }
        onDragStart={() => {
          h.dragStart(i);
        }}
        onDragEnd={h.dragEnd}
      >
        <Icon name="grip" size={14} />
      </td>
      <td className="muted num">{i + 1}</td>
      <td>
        <input
          value={c.name}
          onChange={(e) => {
            h.rename(i, e.target.value.toUpperCase());
          }}
        />
      </td>
      <td className="type" title={type}>
        {type}
      </td>
      <td className="center">
        <input
          type="checkbox"
          checked={c.notNull || !!c.identity}
          disabled={!!c.identity || c.computed !== ''}
          onChange={(e) => {
            h.patch(i, { notNull: e.target.checked });
          }}
        />
      </td>
      <td>
        <input
          value={c.default}
          placeholder="—"
          disabled={c.computed !== '' || !!c.identity}
          title={c.default}
          onChange={(e) => {
            h.patch(i, { default: e.target.value });
          }}
        />
      </td>
      <td>
        <input
          value={c.description}
          title={c.description}
          onChange={(e) => {
            h.patch(i, { description: e.target.value });
          }}
        />
      </td>
      <td>
        <button
          type="button"
          className="icon"
          title="Удалить столбец"
          onClick={(e) => {
            e.stopPropagation();
            h.remove(i);
          }}
        >
          <Icon name="close" size={14} />
        </button>
      </td>
    </tr>
  );
});
