import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { ColumnDetails } from './ColumnDetails';
import {
  blankColumn,
  type Column,
  columnState,
  moved,
  type Table,
  typeText,
  uniqueName,
} from './model';

interface ColumnsTabProps {
  info: api.TableEditorInfo;
  base: Table | null;
  table: Table;
  onChange: (t: Table) => void;
}

// ColumnsTab lists the columns; rows are dragged to change the order and
// the selected one is edited below the list.
export function ColumnsTab({ info, base, table, onChange }: ColumnsTabProps) {
  const [selected, setSelected] = useState(0);
  const [dragged, setDragged] = useState<number>();
  const cols = table.columns;
  const current = cols[selected];

  const setColumns = (columns: Column[]) => {
    onChange({ ...table, columns });
  };
  const setColumn = (i: number, c: Column) => {
    setColumns(cols.map((o, j) => (j === i ? c : o)));
  };
  // A rename follows into keys and indices.
  const rename = (i: number, c: Column) => {
    const old = cols[i]?.name ?? '';
    const ren = (list: string[] | null) => list?.map((n) => (n === old ? c.name : n)) ?? null;
    onChange({
      ...table,
      columns: cols.map((o, j) => (j === i ? c : o)),
      primaryKey: table.primaryKey && {
        ...table.primaryKey,
        columns: ren(table.primaryKey.columns),
      },
      uniques: table.uniques?.map((k) => ({ ...k, columns: ren(k.columns) })) ?? null,
      foreignKeys: table.foreignKeys?.map((k) => ({ ...k, columns: ren(k.columns) })) ?? null,
      indices: table.indices?.map((k) => ({ ...k, columns: ren(k.columns) })) ?? null,
    });
  };
  const add = () => {
    setColumns([
      ...cols,
      blankColumn(
        uniqueName(
          'FIELD_',
          cols.map((c) => c.name),
        ),
      ),
    ]);
    setSelected(cols.length);
  };
  const remove = (i: number) => {
    setColumns(cols.filter((_, j) => j !== i));
    setSelected(Math.max(0, Math.min(selected, cols.length - 2)));
  };
  const removed = base?.columns.filter((o) => !cols.some((c) => c.origName === o.name)) ?? [];

  return (
    <div className="te-columns">
      <div className="te-scroll">
        <table className="te-grid">
          <thead>
            <tr>
              <th />
              <th>#</th>
              <th>Имя</th>
              <th>Тип</th>
              <th>NOT NULL</th>
              <th>По умолчанию</th>
              <th>Описание</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {cols.map((c, i) => (
              <tr
                key={c.origName || `new-${String(i)}`}
                className={`${columnState(c, base)} ${i === selected ? 'selected' : ''} ${i === dragged ? 'dragged' : ''}`}
                onClick={() => {
                  setSelected(i);
                }}
                onDragOver={(e) => {
                  e.preventDefault();
                }}
                onDrop={() => {
                  if (dragged === undefined) return;
                  setColumns(moved(cols, dragged, i));
                  setSelected(i);
                  setDragged(undefined);
                }}
              >
                <td
                  className="drag"
                  draggable
                  title="Перетащите, чтобы изменить порядок"
                  onDragStart={() => {
                    setDragged(i);
                  }}
                  onDragEnd={() => {
                    setDragged(undefined);
                  }}
                >
                  ⋮⋮
                </td>
                <td className="muted">{i + 1}</td>
                <td>
                  <input
                    value={c.name}
                    onChange={(e) => {
                      rename(i, { ...c, name: e.target.value.toUpperCase() });
                    }}
                  />
                </td>
                <td className="type">{typeText(c)}</td>
                <td className="center">
                  <input
                    type="checkbox"
                    checked={c.notNull || !!c.identity}
                    disabled={!!c.identity || c.computed !== ''}
                    onChange={(e) => {
                      setColumn(i, { ...c, notNull: e.target.checked });
                    }}
                  />
                </td>
                <td>
                  <input
                    value={c.default}
                    placeholder="—"
                    disabled={c.computed !== '' || !!c.identity}
                    onChange={(e) => {
                      setColumn(i, { ...c, default: e.target.value });
                    }}
                  />
                </td>
                <td>
                  <input
                    value={c.description}
                    onChange={(e) => {
                      setColumn(i, { ...c, description: e.target.value });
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
                      remove(i);
                    }}
                  >
                    ✕
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <div className="te-actions">
          <button type="button" onClick={add}>
            + столбец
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
                    setColumns([...cols, o]);
                  }}
                >
                  {o.name} ↺
                </button>
              ))}
            </span>
          )}
        </div>
      </div>
      {current && (
        <ColumnDetails
          key={selected}
          info={info}
          column={current}
          existing={!!base?.columns.some((o) => o.name === current.origName)}
          onChange={(c) => {
            setColumn(selected, c);
          }}
        />
      )}
    </div>
  );
}
