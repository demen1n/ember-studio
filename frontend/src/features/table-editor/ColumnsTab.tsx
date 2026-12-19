import { type Dispatch, type SetStateAction, useMemo, useRef, useState } from 'react';

import { startDrag } from '../../shared/drag';
import { Splitter } from '../../shared/Splitter';
import { useStoredFlag, useStoredSize } from '../../shared/useStoredSize';
import type { api } from '../../wailsjs/go/models';
import { ColumnDetails } from './ColumnDetails';
import { ColumnRow, type RowHandlers } from './ColumnRow';
import { blankColumn, type Column, columnState, moved, type Table, uniqueName } from './model';
import { Icon } from '../../shared/Icon';

interface ColumnsTabProps {
  info: api.TableEditorInfo;
  base: Table | null;
  table: Table;
  setTable: Dispatch<SetStateAction<Table | undefined>>;
}

// renamed returns the table with column i renamed; the new name follows
// into keys and indices.
function renamed(t: Table, i: number, name: string): Table {
  const old = t.columns[i]?.name ?? '';
  const ren = (list: string[] | null) => list?.map((n) => (n === old ? name : n)) ?? null;
  return {
    ...t,
    columns: t.columns.map((o, j) => (j === i ? { ...o, name } : o)),
    primaryKey: t.primaryKey && { ...t.primaryKey, columns: ren(t.primaryKey.columns) },
    uniques: t.uniques?.map((k) => ({ ...k, columns: ren(k.columns) })) ?? null,
    foreignKeys: t.foreignKeys?.map((k) => ({ ...k, columns: ren(k.columns) })) ?? null,
    indices: t.indices?.map((k) => ({ ...k, columns: ren(k.columns) })) ?? null,
  };
}

// ColumnsTab lists the columns, with the properties of the selected one in
// a panel on the right. Rows are dragged to change the order.
export function ColumnsTab({ info, base, table, setTable }: ColumnsTabProps) {
  const [selected, setSelected] = useState(0);
  const [dragged, setDragged] = useState<number>();
  const dragFrom = useRef<number>(undefined);
  const [filter, setFilter] = useState('');

  const [nameW, setNameW] = useStoredSize('te.name', 190, 80, 600);
  const [typeW, setTypeW] = useStoredSize('te.type', 150, 80, 600);
  const [defW, setDefW] = useStoredSize('te.default', 110, 60, 600);
  const [sideW, setSideW] = useStoredSize('te.side', 300, 240, 800);
  const [sideOpen, setSideOpen] = useStoredFlag('te.side', true);

  const cols = table.columns;
  const sel = Math.min(selected, cols.length - 1);
  const current = cols[sel];

  const h = useMemo<RowHandlers>(() => {
    const update = (f: (t: Table) => Table) => {
      setTable((t) => t && f(t));
    };
    return {
      select: setSelected,
      rename: (i, name) => {
        update((t) => renamed(t, i, name));
      },
      patch: (i, p) => {
        update((t) => ({ ...t, columns: t.columns.map((o, j) => (j === i ? { ...o, ...p } : o)) }));
      },
      remove: (i) => {
        update((t) => ({ ...t, columns: t.columns.filter((_, j) => j !== i) }));
        setSelected((s) => (s > i ? s - 1 : s));
      },
      dragStart: (i) => {
        dragFrom.current = i;
        setDragged(i);
      },
      dragEnd: () => {
        dragFrom.current = undefined;
        setDragged(undefined);
      },
      drop: (to) => {
        const from = dragFrom.current;
        dragFrom.current = undefined;
        setDragged(undefined);
        if (from === undefined || from === to) return;
        update((t) => ({ ...t, columns: moved(t.columns, from, to) }));
        setSelected(to);
      },
    };
  }, [setTable]);

  const add = () => {
    setTable(
      (t) =>
        t && {
          ...t,
          columns: [
            ...t.columns,
            blankColumn(
              uniqueName(
                'FIELD_',
                t.columns.map((c) => c.name),
              ),
            ),
          ],
        },
    );
    setSelected(cols.length);
    setFilter('');
  };
  const restore = (o: Column) => {
    setTable((t) => t && { ...t, columns: [...t.columns, o] });
  };

  // Drag handle, number, NOT NULL and delete; the description gets the rest.
  const fixedW = 18 + 40 + 84 + 28;
  const descMinW = 150;
  const q = filter.trim().toUpperCase();
  const shown = cols.map((c, i) => ({ c, i })).filter(({ c }) => q === '' || c.name.includes(q));
  const removed = base?.columns.filter((o) => !cols.some((c) => c.origName === o.name)) ?? [];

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
    <div className="te-columns">
      <div className="te-list">
        <div className="te-actions">
          <input
            className="te-filter"
            placeholder="поиск столбца"
            value={filter}
            onChange={(e) => {
              setFilter(e.target.value);
            }}
          />
          <span className="muted">
            {q === ''
              ? `${String(cols.length)} столбцов`
              : `${String(shown.length)} из ${String(cols.length)}`}
          </span>
          <button type="button" onClick={add}>
            <Icon name="plus" />
            столбец
          </button>
          <button
            type="button"
            className="te-side-toggle"
            title={sideOpen ? 'Скрыть свойства столбца' : 'Показать свойства столбца'}
            onClick={() => {
              setSideOpen(!sideOpen);
            }}
          >
            {!sideOpen && <Icon name="left" />}
            свойства
            {sideOpen && <Icon name="right" />}
          </button>
          {removed.length > 0 && (
            <span className="te-removed">
              удаляются:{' '}
              {removed.map((o) => (
                <button
                  key={o.name}
                  type="button"
                  className="link"
                  title="Вернуть столбец"
                  onClick={() => {
                    restore(o);
                  }}
                >
                  {o.name}
                  <Icon name="rollback" size={14} />
                </button>
              ))}
            </span>
          )}
        </div>
        <div className="te-scroll">
          <table className="te-grid" style={{ minWidth: fixedW + nameW + typeW + defW + descMinW }}>
            <colgroup>
              <col style={{ width: 18 }} />
              <col style={{ width: 40 }} />
              <col style={{ width: nameW }} />
              <col style={{ width: typeW }} />
              <col style={{ width: 84 }} />
              <col style={{ width: defW }} />
              <col />
              <col style={{ width: 28 }} />
            </colgroup>
            <thead>
              <tr>
                <th />
                <th>#</th>
                <th>Имя{resizer(nameW, setNameW)}</th>
                <th>Тип{resizer(typeW, setTypeW)}</th>
                <th>NOT NULL</th>
                <th>По умолчанию{resizer(defW, setDefW)}</th>
                <th>Описание</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {shown.map(({ c, i }) => (
                <ColumnRow
                  key={c.origName || `new-${String(i)}`}
                  c={c}
                  i={i}
                  state={columnState(c, base)}
                  selected={i === sel}
                  dragged={i === dragged}
                  draggable={q === ''}
                  h={h}
                />
              ))}
            </tbody>
          </table>
        </div>
      </div>
      {sideOpen && (
        <>
          <Splitter size={sideW} onResize={setSideW} after />
          <aside className="te-side" style={{ width: sideW }}>
            {current ? (
              <>
                <h3 title={current.name}>{current.name}</h3>
                <ColumnDetails
                  key={sel}
                  info={info}
                  column={current}
                  existing={!!base?.columns.some((o) => o.name === current.origName)}
                  onChange={(c) => {
                    h.patch(sel, c);
                  }}
                />
              </>
            ) : (
              <div className="muted">Нет столбцов</div>
            )}
          </aside>
        </>
      )}
    </div>
  );
}
