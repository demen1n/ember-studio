import type { api } from '../../wailsjs/go/models';
import { ColumnList } from './ColumnList';
import { type ForeignKey, type Key, splitNames, type Table } from './model';

interface KeysTabProps {
  info: api.TableEditorInfo;
  table: Table;
  onChange: (t: Table) => void;
}

const actions = ['', 'CASCADE', 'SET NULL', 'SET DEFAULT', 'NO ACTION'];

function ActionSelect({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return (
    <select
      value={value}
      onChange={(e) => {
        onChange(e.target.value);
      }}
    >
      {actions.map((a) => (
        <option key={a} value={a}>
          {a || 'RESTRICT'}
        </option>
      ))}
    </select>
  );
}

// KeysTab edits the primary key, unique keys and foreign keys. An empty
// name lets the server name a new constraint.
export function KeysTab({ info, table, onChange }: KeysTabProps) {
  const names = table.columns.map((c) => c.name);
  const uniques = table.uniques ?? [];
  const fks = table.foreignKeys ?? [];
  const setUnique = (i: number, k: Key) => {
    onChange({ ...table, uniques: uniques.map((o, j) => (j === i ? k : o)) });
  };
  const setFK = (i: number, k: ForeignKey) => {
    onChange({ ...table, foreignKeys: fks.map((o, j) => (j === i ? k : o)) });
  };
  const pk = table.primaryKey;

  return (
    <div className="te-form">
      <h3>Первичный ключ</h3>
      {pk ? (
        <div className="te-line">
          <input
            placeholder="имя (авто)"
            value={pk.name}
            onChange={(e) => {
              onChange({ ...table, primaryKey: { ...pk, name: e.target.value.toUpperCase() } });
            }}
          />
          <ColumnList
            value={pk.columns}
            options={names}
            onChange={(columns) => {
              onChange({ ...table, primaryKey: { ...pk, columns } });
            }}
          />
          <button
            type="button"
            className="icon"
            title="Удалить первичный ключ"
            onClick={() => {
              onChange({ ...table, primaryKey: null });
            }}
          >
            ✕
          </button>
        </div>
      ) : (
        <button
          type="button"
          onClick={() => {
            onChange({ ...table, primaryKey: { name: '', columns: [] } });
          }}
        >
          + первичный ключ
        </button>
      )}

      <h3>Уникальные ключи</h3>
      {uniques.map((k, i) => (
        <div key={i} className="te-line">
          <input
            placeholder="имя (авто)"
            value={k.name}
            onChange={(e) => {
              setUnique(i, { ...k, name: e.target.value.toUpperCase() });
            }}
          />
          <ColumnList
            value={k.columns}
            options={names}
            onChange={(columns) => {
              setUnique(i, { ...k, columns });
            }}
          />
          <button
            type="button"
            className="icon"
            title="Удалить"
            onClick={() => {
              onChange({ ...table, uniques: uniques.filter((_, j) => j !== i) });
            }}
          >
            ✕
          </button>
        </div>
      ))}
      <button
        type="button"
        onClick={() => {
          onChange({ ...table, uniques: [...uniques, { name: '', columns: [] }] });
        }}
      >
        + UNIQUE
      </button>

      <h3>Внешние ключи</h3>
      {fks.map((k, i) => (
        <div key={i} className="te-line">
          <input
            placeholder="имя (авто)"
            value={k.name}
            onChange={(e) => {
              setFK(i, { ...k, name: e.target.value.toUpperCase() });
            }}
          />
          <ColumnList
            value={k.columns}
            options={names}
            onChange={(columns) => {
              setFK(i, { ...k, columns });
            }}
          />
          <span className="muted">→</span>
          <select
            value={k.refTable}
            onChange={(e) => {
              setFK(i, { ...k, refTable: e.target.value });
            }}
          >
            <option value="">таблица…</option>
            {!info.tables.includes(k.refTable) && k.refTable && (
              <option value={k.refTable}>{k.refTable}</option>
            )}
            {info.tables.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </select>
          <input
            placeholder="столбцы (первичный ключ)"
            title="Через запятую; пусто — первичный ключ таблицы"
            value={(k.refColumns ?? []).join(', ')}
            onChange={(e) => {
              setFK(i, { ...k, refColumns: splitNames(e.target.value.toUpperCase()) });
            }}
          />
          <label>
            ON UPDATE{' '}
            <ActionSelect
              value={k.onUpdate}
              onChange={(onUpdate) => {
                setFK(i, { ...k, onUpdate });
              }}
            />
          </label>
          <label>
            ON DELETE{' '}
            <ActionSelect
              value={k.onDelete}
              onChange={(onDelete) => {
                setFK(i, { ...k, onDelete });
              }}
            />
          </label>
          <button
            type="button"
            className="icon"
            title="Удалить"
            onClick={() => {
              onChange({ ...table, foreignKeys: fks.filter((_, j) => j !== i) });
            }}
          >
            ✕
          </button>
        </div>
      ))}
      <button
        type="button"
        onClick={() => {
          onChange({
            ...table,
            foreignKeys: [
              ...fks,
              { name: '', columns: [], refTable: '', refColumns: [], onUpdate: '', onDelete: '' },
            ],
          });
        }}
      >
        + внешний ключ
      </button>
    </div>
  );
}
