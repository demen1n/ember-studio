import { useEffect, useState } from 'react';

import { errorText } from '../../shared/errors';
import { Icon } from '../../shared/Icon';
import { FilterSQL } from '../../wailsjs/go/api/App';
import type { query } from '../../wailsjs/go/models';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import {
  type Condition,
  type Kind,
  kindOf,
  needsValue,
  newCondition,
  normalize,
  type Op,
  opsOf,
  type Ready,
} from './filter';
import { filterConds } from './filterConds';

const opLabels: Record<Op, string> = {
  eq: 'равно',
  ne: 'не равно',
  gt: 'больше',
  ge: 'больше или равно',
  lt: 'меньше',
  le: 'меньше или равно',
  contains: 'содержит',
  starts: 'начинается с',
  true: 'истина',
  false: 'ложь',
  null: 'пусто',
  notNull: 'не пусто',
};

const hints: Partial<Record<Kind, string>> = {
  number: 'число',
  date: '31.12.2024',
  time: '09:30',
  timestamp: '31.12.2024 09:30',
};

interface FilterPanelProps {
  columns: query.Column[];
  conds: Condition[];
  used: Ready[];
  onChange: (conds: Condition[]) => void;
  onApply?: () => void; // asks the server; without it changes apply at once
}

const kindAt = (columns: query.Column[], col: number) => kindOf(columns[col]?.type ?? '');

// FilterPanel edits the conditions of a result and shows them as WHERE.
export function FilterPanel({ columns, conds, used, onChange, onApply }: FilterPanelProps) {
  const patch = (id: number, p: Partial<Condition>) => {
    onChange(conds.map((c) => (c.id === id ? { ...c, ...p } : c)));
  };

  return (
    <div className="filter-panel">
      <div className="filter-conds">
        {conds.map((c, n) => {
          const kind = kindAt(columns, c.col);
          const bad = needsValue(c.op) && c.value !== '' && normalize(kind, c.value) === undefined;
          return (
            <div key={c.id} className="filter-cond">
              {n === 0 ? (
                <span className="join" />
              ) : (
                <select
                  className="join"
                  value={c.or ? 'or' : 'and'}
                  onChange={(e) => {
                    patch(c.id, { or: e.target.value === 'or' });
                  }}
                >
                  <option value="and">И</option>
                  <option value="or">ИЛИ</option>
                </select>
              )}
              <select
                value={c.col}
                onChange={(e) => {
                  const col = Number(e.target.value);
                  const ops = opsOf(kindAt(columns, col));
                  patch(c.id, { col, op: ops.includes(c.op) ? c.op : (ops[0] ?? 'null') });
                }}
              >
                {columns.map((col, i) => (
                  <option key={i} value={i}>
                    {col.name || `столбец ${String(i + 1)}`}
                  </option>
                ))}
              </select>
              <select
                value={c.op}
                onChange={(e) => {
                  patch(c.id, { op: e.target.value as Op });
                }}
              >
                {opsOf(kind).map((op) => (
                  <option key={op} value={op}>
                    {opLabels[op]}
                  </option>
                ))}
              </select>
              {needsValue(c.op) && (
                <input
                  className={bad ? 'bad' : ''}
                  placeholder={hints[kind] ?? 'значение'}
                  title={bad ? `Не подходит столбцу, нужно: ${hints[kind] ?? 'значение'}` : ''}
                  value={c.value}
                  onChange={(e) => {
                    patch(c.id, { value: e.target.value });
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') onApply?.();
                  }}
                />
              )}
              <button
                type="button"
                className="icon"
                title="Убрать условие"
                aria-label="Убрать условие"
                onClick={() => {
                  onChange(conds.filter((x) => x.id !== c.id));
                }}
              >
                <Icon name="close" size={14} />
              </button>
            </div>
          );
        })}
        <button
          type="button"
          onClick={() => {
            onChange([
              ...conds,
              newCondition(
                columns.map((c) => c.type),
                conds,
              ),
            ]);
          }}
        >
          <Icon name="plus" />
          условие
        </button>
        {onApply && (
          <button type="button" className="primary" onClick={onApply}>
            Отобрать
          </button>
        )}
      </div>
      <WhereText columns={columns} used={used} />
    </div>
  );
}

// WhereText shows the conditions in SQL, with the names of the result.
function WhereText({ columns, used }: { columns: query.Column[]; used: Ready[] }) {
  const [sql, setSql] = useState('');
  useEffect(() => {
    let stale = false;
    const show = (s: string) => {
      if (!stale) setSql(s);
    };
    FilterSQL(filterConds(columns, used)).then(show, (e: unknown) => {
      show(errorText(e));
    });
    return () => {
      stale = true;
    };
  }, [columns, used]);

  if (used.length === 0) return <div className="filter-where muted">нет условий</div>;
  return (
    <div className="filter-where">
      <code>WHERE {sql}</code>
      <button
        type="button"
        title="Имена — как в результате: у выражений и псевдонимов в самом запросе они другие"
        onClick={() => void ClipboardSetText(`WHERE ${sql}`)}
      >
        Копировать
      </button>
    </div>
  );
}
