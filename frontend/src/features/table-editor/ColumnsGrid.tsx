import { useCallback, useMemo } from 'react';

import { useScale } from '../../app/scale';
import { startDrag } from '../../shared/drag';
import { Icon } from '../../shared/Icon';
import { useStoredSize } from '../../shared/useStoredSize';
import type { api } from '../../wailsjs/go/models';
import { ColumnRow, type RowHandlers } from './ColumnRow';
import { keyMarks, targets } from './columnView';
import { type ExtraColumn, type ExtraColumns, extraTitles } from './extraColumns';
import { type Column, columnState, type Table } from './model';

interface ColumnsGridProps {
  info: api.TableEditorInfo;
  base: Table | null;
  table: Table;
  rows: { c: Column; i: number }[]; // the columns to show, by their index
  selected: number;
  dragged: number | undefined;
  draggable: boolean;
  extra: ExtraColumns['shown'];
  h: RowHandlers;
  onAdd: () => void;
  onOpenObject: (kind: string, name: string) => void;
}

// ColumnsGrid is the list of columns, with the fields edited in place.
export function ColumnsGrid(props: ColumnsGridProps) {
  const { info, base, table, rows, selected, dragged, draggable, extra, h } = props;
  const { onAdd, onOpenObject } = props;
  const scale = useScale();
  const [nameW, setNameW] = useStoredSize('te.name', 190, 80, 600);
  const [typeW, setTypeW] = useStoredSize('te.type', 150, 80, 600);
  const [domainW, setDomainW] = useStoredSize('te.domain', 120, 60, 600);
  const [defW, setDefW] = useStoredSize('te.default', 110, 60, 600);

  // Drag handle, number, keys and NOT NULL; the description gets the rest.
  const [dragW, numW, keysW, nullW] = [18 * scale, 36 * scale, 48 * scale, 76 * scale] as const;
  const fixedW = dragW + numW + keysW + nullW;
  const descMinW = 150;
  const extraW = extra.reduce((sum, c) => sum + c.width, 0);
  const marks = useMemo(() => keyMarks(table), [table]);
  const refs = useMemo(() => targets(table), [table]);
  // The rows are memoized: the list is the same until it changes.
  const shownIds = extra.map((c) => c.id).join();
  const ids = useMemo(
    () => shownIds.split(',').filter((id) => id !== '') as ExtraColumn[],
    [shownIds],
  );
  const openTable = useCallback(
    (name: string) => {
      onOpenObject('table', name);
    },
    [onOpenObject],
  );

  const resizer = (width: number, set: (n: number) => void) => (
    <span
      className="col-resize"
      onPointerDown={(e) => {
        startDrag(e, (dx) => {
          set(width + dx);
        });
      }}
    />
  );

  return (
    <div className="te-scroll">
      <table
        className="te-grid"
        style={{ minWidth: fixedW + nameW + typeW + domainW + defW + extraW + descMinW }}
      >
        <colgroup>
          <col style={{ width: dragW }} />
          <col style={{ width: numW }} />
          <col style={{ width: keysW }} />
          <col style={{ width: nameW }} />
          <col style={{ width: typeW }} />
          <col style={{ width: domainW }} />
          <col style={{ width: nullW }} />
          <col style={{ width: defW }} />
          {extra.map((c) => (
            <col key={c.id} style={{ width: c.width }} />
          ))}
          <col />
        </colgroup>
        <thead>
          <tr>
            <th />
            <th className="num">#</th>
            <th title="Ключи: PK — первичный, UQ — уникальный, FK — внешний">Ключ</th>
            <th>Имя{resizer(nameW, setNameW)}</th>
            <th>Тип{resizer(typeW, setTypeW)}</th>
            <th>Домен{resizer(domainW, setDomainW)}</th>
            <th>NOT NULL</th>
            <th>По умолчанию{resizer(defW, setDefW)}</th>
            {extra.map((c) => (
              <th key={c.id}>{extraTitles[c.id]}</th>
            ))}
            <th>Описание</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(({ c, i }) => (
            <ColumnRow
              key={c.origName || `new-${String(i)}`}
              c={c}
              i={i}
              state={columnState(c, base)}
              keys={marks.get(c.name)}
              extra={ids}
              targets={refs.get(c.name)}
              info={info}
              onOpenTable={openTable}
              selected={i === selected}
              dragged={i === dragged}
              draggable={draggable}
              h={h}
            />
          ))}
          <tr className="flat te-add">
            <td colSpan={9 + extra.length}>
              <button
                type="button"
                title="Добавить столбец в конец (Insert — после выбранного)"
                onClick={() => {
                  onAdd();
                }}
              >
                <Icon name="plus" />
                Столбец
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  );
}
