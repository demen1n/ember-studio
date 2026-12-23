import { type Dispatch, type SetStateAction, useMemo, useRef, useState } from 'react';

import { Splitter } from '../../shared/Splitter';
import { useStoredFlag, useStoredSize } from '../../shared/useStoredSize';
import type { api } from '../../wailsjs/go/models';
import { ColumnDetails } from './ColumnDetails';
import { ColumnUses } from './ColumnUses';
import type { RowHandlers } from './ColumnRow';
import { ColumnsGrid } from './ColumnsGrid';
import { useExtraColumns } from './extraColumns';
import { ColumnsBar } from './ColumnsBar';
import { ColumnContextMenu } from './ColumnContextMenu';
import { newIndex } from './columnMenu';
import { ForeignKeyDialog } from './ForeignKeyDialog';
import { blankColumn, type Column, moved, type Table, uniqueName } from './model';
import { useColumnKeys } from './useColumnKeys';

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

  const [propsH, setPropsH] = useStoredSize('te.props', 130, 60, 800);
  const extra = useExtraColumns();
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
          extra={extra.all}
          propsOpen={propsOpen}
          onProps={() => {
            setPropsOpen(!propsOpen);
          }}
        />
        <ColumnsGrid
          info={info}
          base={base}
          table={table}
          rows={shown}
          selected={sel}
          dragged={dragged}
          draggable={q === ''}
          extra={extra.shown}
          h={h}
          onAdd={add}
          onOpenObject={onOpenObject}
        />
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
