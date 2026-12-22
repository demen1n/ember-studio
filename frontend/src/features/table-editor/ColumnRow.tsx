import { memo } from 'react';

import type { KeyMark } from './columnView';
import { type Column, typeText } from './model';
import { Icon } from '../../shared/Icon';

// RowHandlers are stable across renders, so that editing one row does not
// re-render the others.
export interface RowHandlers {
  select: (i: number) => void;
  rename: (i: number, name: string) => void;
  patch: (i: number, p: Partial<Column>) => void;
  remove: (i: number) => void;
  menu: (i: number, x: number, y: number) => void;
  dragStart: (i: number) => void;
  dragEnd: () => void;
  drop: (i: number) => void;
  move: (from: number, to: number) => void;
}

interface ColumnRowProps {
  c: Column;
  i: number; // index in the table, not in the filtered list
  state: string; // new, changed or ""
  keys: KeyMark[] | undefined;
  selected: boolean;
  dragged: boolean;
  draggable: boolean;
  h: RowHandlers;
}

export const ColumnRow = memo(function ColumnRow({
  c,
  i,
  state,
  keys,
  selected,
  dragged,
  draggable,
  h,
}: ColumnRowProps) {
  const type = typeText(c);
  return (
    <tr
      data-column={i}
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
      onContextMenu={(e) => {
        e.preventDefault();
        h.select(i);
        h.menu(i, e.clientX, e.clientY);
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
      <td className="keys">
        {keys?.map((k) => (
          <span key={k.name} className={`key-mark ${k.kind.toLowerCase()}`} title={k.hint}>
            {k.kind}
          </span>
        ))}
      </td>
      <td className="name">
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
      <td className="type" title={c.domain}>
        {c.domain}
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
    </tr>
  );
});
