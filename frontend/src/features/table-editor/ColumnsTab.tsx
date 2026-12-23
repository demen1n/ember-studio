import { type Dispatch, type SetStateAction, useMemo, useRef, useState } from 'react';

import { useScale } from '../../app/scale';
import { startDrag } from '../../shared/drag';
import { Splitter } from '../../shared/Splitter';
import { useStoredFlag, useStoredSize } from '../../shared/useStoredSize';
import type { api } from '../../wailsjs/go/models';
import { ColumnDetails } from './ColumnDetails';
import { ColumnUses } from './ColumnUses';
import { ColumnRow, type RowHandlers } from './ColumnRow';
import { ColumnsBar } from './ColumnsBar';
import { ColumnContextMenu } from './ColumnContextMenu';
import { newIndex } from './columnMenu';
import { keyMarks } from './columnView';
import { ForeignKeyDialog } from './ForeignKeyDialog';
import { blankColumn, type Column, columnState, moved, type Table, uniqueName } from './model';
import { useColumnKeys } from './useColumnKeys';
import { Icon } from '../../shared/Icon';

interface ColumnsTabProps {
  connId: string;
  docId: string;
  info: api.TableEditorInfo;
  base: Table | null;
  table: Table;
  setTable: Dispatch<SetStateAction<Table | undefined>>;
  onOpenObject: (kind: string, name: string) => void;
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
// a panel below. Rows are dragged to change the order.
export function ColumnsTab(props: ColumnsTabProps) {
  const { connId, docId, info, base, table, setTable, onOpenObject } = props;
  const [selected, setSelected] = useState(0);
  const [dragged, setDragged] = useState<number>();
  const dragFrom = useRef<number>(undefined);
  const [filter, setFilter] = useState<string>(); // undefined: no search
  const [menu, setMenu] = useState<{ i: number; x: number; y: number }>();
  const [fkColumn, setFkColumn] = useState<string>(); // a foreign key is being made for it

  const scale = useScale();
  const [nameW, setNameW] = useStoredSize('te.name', 190, 80, 600);
  const [typeW, setTypeW] = useStoredSize('te.type', 150, 80, 600);
  const [domainW, setDomainW] = useStoredSize('te.domain', 120, 60, 600);
  const [defW, setDefW] = useStoredSize('te.default', 110, 60, 600);
  const [propsH, setPropsH] = useStoredSize('te.props', 130, 60, 800);
  const [propsOpen, setPropsOpen] = useStoredFlag('te.props', true);

  const cols = table.columns;
  const sel = Math.min(selected, cols.length - 1);
  const current = cols[sel];

  const h = useMemo<RowHandlers>(() => {
    const update = (f: (t: Table) => Table) => {
      setTable((t) => t && f(t));
    };
    const move = (from: number, to: number) => {
      update((t) => ({ ...t, columns: moved(t.columns, from, to) }));
      setSelected(to);
    };
    return {
      select: setSelected,
      move,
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
      menu: (i, x, y) => {
        setMenu({ i, x, y });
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
        move(from, to);
      },
    };
  }, [setTable]);

  // add puts a new column after column i, or at the end.
  const add = (after = cols.length - 1) => {
    const at = Math.min(after + 1, cols.length);
    setTable((t) => {
      if (!t) return t;
      const name = uniqueName(
        'FIELD_',
        t.columns.map((c) => c.name),
      );
      const columns = [...t.columns];
      columns.splice(at, 0, blankColumn(name));
      return { ...t, columns };
    });
    setSelected(at);
    setFilter(undefined);
  };
  const restore = (o: Column) => {
    setTable((t) => t && { ...t, columns: [...t.columns, o] });
  };

  // Drag handle, number, keys and NOT NULL; the description gets the rest.
  const [dragW, numW, keysW, nullW] = [18 * scale, 36 * scale, 48 * scale, 76 * scale] as const;
  const fixedW = dragW + numW + keysW + nullW;
  const descMinW = 150;
  const q = (filter ?? '').trim().toUpperCase();
  const shown = cols.map((c, i) => ({ c, i })).filter(({ c }) => q === '' || c.name.includes(q));
  const keys = useColumnKeys({
    cols,
    shown: shown.map((r) => r.i),
    sel,
    sortable: q === '',
    h,
    add: () => {
      add(sel);
    },
    search: () => {
      setFilter(filter ?? '');
    },
  });
  const removed = base?.columns.filter((o) => !cols.some((c) => c.origName === o.name)) ?? [];
  const marks = useMemo(() => keyMarks(table), [table]);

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
    <div className="te-columns stacked">
      <div className="te-list" tabIndex={-1} {...keys}>
        <ColumnsBar
          current={current}
          filter={filter}
          onFilter={setFilter}
          shown={shown.length}
          total={cols.length}
          removed={removed}
          onRestore={restore}
          propsOpen={propsOpen}
          onProps={() => {
            setPropsOpen(!propsOpen);
          }}
        />
        <div className="te-scroll">
          <table
            className="te-grid"
            style={{ minWidth: fixedW + nameW + typeW + domainW + defW + descMinW }}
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
                <th>Описание</th>
              </tr>
            </thead>
            <tbody>
              {shown.map(({ c, i }) => (
                <ColumnRow
                  key={c.origName || `new-${String(i)}`}
                  c={c}
                  i={i}
                  state={columnState(c, base)}
                  keys={marks.get(c.name)}
                  selected={i === sel}
                  dragged={i === dragged}
                  draggable={q === ''}
                  h={h}
                />
              ))}
              <tr className="flat te-add">
                <td colSpan={9}>
                  <button
                    type="button"
                    title="Добавить столбец в конец (Insert — после выбранного)"
                    onClick={() => {
                      add();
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
      </div>
      {menu && (
        <ColumnContextMenu
          x={menu.x}
          y={menu.y}
          table={table}
          column={cols[menu.i]}
          onAdd={() => {
            add(menu.i);
          }}
          onRemove={() => {
            h.remove(menu.i);
          }}
          onForeignKey={setFkColumn}
          onIndex={(column) => {
            setTable((t) => t && { ...t, indices: [...(t.indices ?? []), newIndex(t, column)] });
          }}
          onOpenTable={(name) => {
            onOpenObject('table', name);
          }}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
      {fkColumn !== undefined && (
        <ForeignKeyDialog
          connId={connId}
          docId={docId}
          info={info}
          base={base}
          table={table}
          column={fkColumn}
          onCreate={(k) => {
            setTable((t) => t && { ...t, foreignKeys: [...(t.foreignKeys ?? []), k] });
            setFkColumn(undefined);
          }}
          onCancel={() => {
            setFkColumn(undefined);
          }}
        />
      )}
      {propsOpen && (
        <>
          <Splitter size={propsH} onResize={setPropsH} after horizontal />
          <section className="te-props" aria-label="Свойства столбца" style={{ height: propsH }}>
            {current ? (
              <>
                <ColumnDetails
                  key={sel}
                  info={info}
                  column={current}
                  existing={!!base?.columns.some((o) => o.name === current.origName)}
                  onChange={(c) => {
                    h.patch(sel, c);
                  }}
                />
                <ColumnUses
                  connId={connId}
                  base={base}
                  table={table}
                  column={current}
                  onOpen={onOpenObject}
                />
              </>
            ) : (
              <div className="muted">Нет столбцов</div>
            )}
          </section>
        </>
      )}
    </div>
  );
}
