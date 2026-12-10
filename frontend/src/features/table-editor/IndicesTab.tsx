import type { api } from '../../wailsjs/go/models';
import { ColumnList } from './ColumnList';
import { type Index, type Table, uniqueName } from './model';

interface IndicesTabProps {
  info: api.TableEditorInfo;
  table: Table;
  onChange: (t: Table) => void;
}

// IndicesTab edits the indices that do not belong to constraints.
export function IndicesTab({ info, table, onChange }: IndicesTabProps) {
  const list = table.indices ?? [];
  const names = table.columns.map((c) => c.name);
  const set = (i: number, ix: Index) => {
    onChange({ ...table, indices: list.map((o, j) => (j === i ? ix : o)) });
  };
  const flag = (i: number, ix: Index, key: 'unique' | 'descending' | 'active', title: string) => (
    <label className="check">
      <input
        type="checkbox"
        checked={ix[key]}
        onChange={(e) => {
          set(i, { ...ix, [key]: e.target.checked });
        }}
      />
      {title}
    </label>
  );
  return (
    <div className="te-form">
      {list.map((ix, i) => (
        <div key={i} className="te-block">
          <div className="te-line">
            <input
              value={ix.name}
              placeholder="имя"
              onChange={(e) => {
                set(i, { ...ix, name: e.target.value.toUpperCase() });
              }}
            />
            {flag(i, ix, 'unique', 'UNIQUE')}
            {flag(i, ix, 'descending', 'DESC')}
            {flag(i, ix, 'active', 'активен')}
            <button
              type="button"
              className="icon"
              title="Удалить индекс"
              onClick={() => {
                onChange({ ...table, indices: list.filter((_, j) => j !== i) });
              }}
            >
              ✕
            </button>
          </div>
          <div className="te-line">
            {ix.expression === '' ? (
              <>
                <span className="muted">столбцы</span>
                <ColumnList
                  value={ix.columns}
                  options={names}
                  onChange={(columns) => {
                    set(i, { ...ix, columns });
                  }}
                />
                <button
                  type="button"
                  className="link"
                  onClick={() => {
                    set(i, {
                      ...ix,
                      columns: [],
                      expression: (ix.columns ?? []).join(' || ') || '1',
                    });
                  }}
                >
                  выражение…
                </button>
              </>
            ) : (
              <label className="wide">
                COMPUTED BY
                <input
                  value={ix.expression}
                  onChange={(e) => {
                    set(i, { ...ix, expression: e.target.value });
                  }}
                />
              </label>
            )}
          </div>
          <div className="te-line">
            <label
              className="wide"
              title={info.major < 5 ? 'Частичные индексы — с Firebird 5' : ''}
            >
              WHERE
              <input
                value={ix.condition}
                placeholder="условие частичного индекса"
                disabled={info.major < 5 && ix.condition === ''}
                onChange={(e) => {
                  set(i, { ...ix, condition: e.target.value });
                }}
              />
            </label>
            <label className="wide">
              Описание
              <input
                value={ix.description}
                onChange={(e) => {
                  set(i, { ...ix, description: e.target.value });
                }}
              />
            </label>
          </div>
        </div>
      ))}
      <button
        type="button"
        onClick={() => {
          const name = uniqueName(
            `IX_${table.name}_`,
            list.map((x) => x.name),
          );
          onChange({
            ...table,
            indices: [
              ...list,
              {
                name,
                unique: false,
                descending: false,
                active: true,
                columns: [],
                expression: '',
                condition: '',
                description: '',
              },
            ],
          });
        }}
      >
        + индекс
      </button>
    </div>
  );
}
