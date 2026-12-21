import {
  type Dispatch,
  type KeyboardEvent,
  type SetStateAction,
  useMemo,
  useRef,
  useState,
} from 'react';

import { ContextMenu, type MenuItem } from '../../shared/ContextMenu';
import { startDrag } from '../../shared/drag';
import { Splitter } from '../../shared/Splitter';
import { useStoredFlag, useStoredSize } from '../../shared/useStoredSize';
import type { api } from '../../wailsjs/go/models';
import { ColumnDetails } from './ColumnDetails';
import { ColumnRow, type RowHandlers } from './ColumnRow';
import { ColumnsBar } from './ColumnsBar';
import { columnDefinition, keyMarks } from './columnView';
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
  const [filter, setFilter] = useState<string>(); // undefined: no search
  const [menu, setMenu] = useState<{ i: number; x: number; y: number }>();

  const [nameW, setNameW] = useStoredSize('te.name', 190, 80, 600);
  const [typeW, setTypeW] = useStoredSize('te.type', 150, 80, 600);
  const [domainW, setDomainW] = useStoredSize('te.domain', 120, 60, 600);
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
        update((t) => ({ ...t, columns: moved(t.columns, from, to) }));
        setSelected(to);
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

  // Insert adds a column after the selected one, Ctrl+Delete drops it,
  // Ctrl+F searches. In a field too: Ctrl+Delete there would delete a word.
  const onKey = (e: KeyboardEvent) => {
    if (e.key === 'Insert' && !e.ctrlKey && !e.shiftKey && !e.altKey) add(sel);
    else if (e.key === 'Delete' && e.ctrlKey && current) h.remove(sel);
    else if (e.key.toLowerCase() === 'f' && e.ctrlKey) setFilter(filter ?? '');
    else return;
    e.preventDefault();
  };

  const menuItems = (i: number): MenuItem[] => {
    const c = cols[i];
    return [
      {
        label: 'Добавить столбец после',
        hint: 'Insert',
        onClick: () => {
          add(i);
        },
      },
      {
        label: 'Копировать определение',
        disabled: !c,
        onClick: () => {
          if (c) void navigator.clipboard.writeText(columnDefinition(c));
        },
      },
      {
        label: 'Удалить столбец',
        hint: 'Ctrl+Del',
        danger: true,
        divider: true,
        onClick: () => {
          h.remove(i);
        },
      },
    ];
  };

  // Drag handle, number, keys and NOT NULL; the description gets the rest.
  const fixedW = 18 + 36 + 48 + 76;
  const descMinW = 150;
  const q = (filter ?? '').trim().toUpperCase();
  const shown = cols.map((c, i) => ({ c, i })).filter(({ c }) => q === '' || c.name.includes(q));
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
    <div className="te-columns">
      <div className="te-list" tabIndex={-1} onKeyDown={onKey}>
        <ColumnsBar
          current={current}
          filter={filter}
          onFilter={setFilter}
          shown={shown.length}
          total={cols.length}
          removed={removed}
          onRestore={restore}
          sideOpen={sideOpen}
          onSide={() => {
            setSideOpen(!sideOpen);
          }}
        />
        <div className="te-scroll">
          <table
            className="te-grid"
            style={{ minWidth: fixedW + nameW + typeW + domainW + defW + descMinW }}
          >
            <colgroup>
              <col style={{ width: 18 }} />
              <col style={{ width: 36 }} />
              <col style={{ width: 48 }} />
              <col style={{ width: nameW }} />
              <col style={{ width: typeW }} />
              <col style={{ width: domainW }} />
              <col style={{ width: 76 }} />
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
              <tr className="te-add">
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
        <ContextMenu
          x={menu.x}
          y={menu.y}
          items={menuItems(menu.i)}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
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
