import { useEffect, useMemo, useState } from 'react';

import { OpenTable } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { typeName } from './columnView';
import { findTables, fits, pairColumns, targetKeys } from './foreignKey';
import { type ForeignKey, fromGo, refActions, type Table } from './model';
import { useOrphans } from './useOrphans';

interface ForeignKeyDialogProps {
  connId: string;
  docId: string;
  info: api.TableEditorInfo;
  base: Table | null; // on the server; null for a new table
  table: Table;
  column: string; // the key is made for
  onCreate: (k: ForeignKey) => void;
  onCancel: () => void;
}

// ForeignKeyDialog makes a foreign key from a column: the table it refers
// to, one of its keys, and a column for each column of that key.
export function ForeignKeyDialog(props: ForeignKeyDialogProps) {
  const { connId, docId, info, base, table, column, onCreate, onCancel } = props;
  const [name, setName] = useState('');
  const [query, setQuery] = useState('');
  const [refTable, setRefTable] = useState('');
  const [target, setTarget] = useState<{ table?: Table; error: string }>();
  const [keyIndex, setKeyIndex] = useState(0);
  const [columns, setColumns] = useState<string[]>([]);
  const [onUpdate, setOnUpdate] = useState('');
  const [onDelete, setOnDelete] = useState('');

  const own = useMemo(() => table.columns.filter((c) => !c.computed), [table]);
  const names = own.map((c) => c.name);
  const shown = useMemo(() => findTables(info.tables, query, column), [info.tables, query, column]);

  useEffect(() => {
    if (!refTable) return;
    let stale = false;
    OpenTable(connId, refTable).then(
      (t) => {
        if (stale) return;
        const got = fromGo(t);
        setTarget({ table: got, error: '' });
        setKeyIndex(0);
        setColumns(
          pairColumns(
            column,
            table.columns.map((c) => c.name),
            targetKeys(got)[0]?.columns ?? [],
          ),
        );
      },
      (e: unknown) => {
        if (!stale) setTarget({ error: errorText(e) });
      },
    );
    return () => {
      stale = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- the table does not change under the dialog
  }, [connId, refTable]);

  const loaded = target?.table?.name === refTable ? target.table : undefined;
  const keys = loaded ? targetKeys(loaded) : [];
  const key = keys[keyIndex];
  const pairs = (key?.columns ?? []).map((ref, i) => {
    const mine = own.find((c) => c.name === columns[i]);
    const theirs = loaded?.columns.find((c) => c.name === ref);
    return { ref, mine, theirs, ok: !mine || !theirs || fits(mine, theirs, info.charset) };
  });
  const complete = pairs.length > 0 && pairs.every((p) => p.mine);
  const typesFit = pairs.every((p) => p.ok);
  const twice = new Set(columns).size < columns.length;
  const setNull = onDelete === 'SET NULL' || onUpdate === 'SET NULL';
  const notNull = pairs.filter((p) => p.mine?.notNull).map((p) => p.mine?.name);

  const onServer = pairs.map((p) => p.mine?.origName ?? '');
  const countable = base !== null && complete && typesFit && !twice && onServer.every(Boolean);
  const orphans = useOrphans(
    connId,
    `${docId}-orphans`,
    countable && key
      ? { table: base.name, columns: onServer, refTable, refColumns: key.columns }
      : undefined,
  );

  const pick = (t: string) => {
    setRefTable(t);
    if (t !== refTable) setTarget(undefined);
  };
  const create = () => {
    if (!key || !complete || twice) return;
    onCreate({
      name: name.trim(),
      columns,
      refTable,
      refColumns: key.columns,
      onUpdate,
      onDelete,
    });
  };

  return (
    <div className="modal-backdrop">
      <div
        className="modal fk-modal"
        role="dialog"
        aria-label="Внешний ключ"
        onKeyDown={(e) => {
          if (e.key === 'Escape') onCancel();
        }}
      >
        <h2>
          Внешний ключ: {table.name}.{column}
        </h2>
        <label>
          Имя ключа
          <input
            placeholder="Необязательно: пустое — имя даст сервер"
            value={name}
            onChange={(e) => {
              setName(e.target.value.toUpperCase());
            }}
          />
        </label>
        <label>
          Ссылается на таблицу
          <input
            type="search"
            autoFocus
            placeholder="Начните вводить имя"
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
            }}
            onKeyDown={(e) => {
              if (e.key !== 'Enter' || shown[0] === undefined) return;
              e.preventDefault();
              pick(shown[0]);
            }}
          />
        </label>
        <div className="fk-tables" role="listbox" aria-label="Таблицы">
          {shown.map((t) => (
            <button
              key={t}
              type="button"
              role="option"
              aria-selected={t === refTable}
              className={t === refTable ? 'selected' : undefined}
              onClick={() => {
                pick(t);
              }}
            >
              {t}
            </button>
          ))}
          {shown.length === 0 && <span className="muted">Таблиц не найдено</span>}
        </div>
        {refTable && !loaded && !target?.error && <div className="muted">Загрузка…</div>}
        {target?.error && <div className="status-error">{target.error}</div>}
        {loaded && keys.length === 0 && (
          <div className="warn-banner">
            У таблицы {refTable} нет первичного или уникального ключа: ссылаться не на что.
          </div>
        )}
        {key && (
          <>
            <label>
              Ключ таблицы {refTable}
              <select
                value={keyIndex}
                onChange={(e) => {
                  const i = Number(e.target.value);
                  setKeyIndex(i);
                  setColumns(pairColumns(column, names, keys[i]?.columns ?? []));
                }}
              >
                {keys.map((k, i) => (
                  <option key={k.title} value={i}>
                    {k.title}
                  </option>
                ))}
              </select>
            </label>
            <div className="fk-pairs">
              {pairs.map((p, i) => (
                <div key={p.ref} className="fk-pair">
                  <select
                    aria-label={`Столбец для ${p.ref}`}
                    value={columns[i] ?? ''}
                    onChange={(e) => {
                      setColumns(columns.map((c, j) => (j === i ? e.target.value : c)));
                    }}
                  >
                    <option value="">Столбец…</option>
                    {names.map((n) => (
                      <option key={n} value={n}>
                        {n}
                      </option>
                    ))}
                  </select>
                  <span>
                    → {refTable}.{p.ref}
                  </span>
                  {!p.ok && p.mine && p.theirs && (
                    <span className="status-error">
                      {typeName(p.mine.type)} и {typeName(p.theirs.type)}
                    </span>
                  )}
                </div>
              ))}
            </div>
            {!typesFit && (
              <div className="warn-banner">
                Типы не подходят друг другу: сервер такой ключ не создаст. У текстовых столбцов
                должны совпадать кодировка и COLLATE.
              </div>
            )}
            {twice && <div className="warn-banner">Столбец выбран дважды.</div>}
            <div className="fk-actions">
              <ActionSelect title="ON DELETE" value={onDelete} onChange={setOnDelete} />
              <ActionSelect title="ON UPDATE" value={onUpdate} onChange={setOnUpdate} />
            </div>
            {setNull && notNull.length > 0 && (
              <div className="warn-banner">
                SET NULL не сработает: столбец {notNull.join(', ')} объявлен NOT NULL.
              </div>
            )}
            <div className="fk-check">
              {orphans.busy ? (
                <button type="button" onClick={orphans.stop}>
                  Остановить
                </button>
              ) : (
                <button
                  type="button"
                  disabled={!countable}
                  title="Строки со значением, которого нет в другой таблице: с ними сервер ключ не создаст"
                  onClick={orphans.run}
                >
                  Проверить данные
                </button>
              )}
              {orphans.busy && <span className="muted">Подсчёт…</span>}
              {orphans.error && <span className="status-error">{orphans.error}</span>}
              {orphans.count === 0 && <span className="status-ok">Строк без пары нет</span>}
              {(orphans.count ?? 0) > 0 && (
                <span className="status-error">Строк без пары: {orphans.count}</span>
              )}
            </div>
          </>
        )}
        <div className="muted">
          Ключ создаётся вместе с другими правками таблицы, по «Применить».
        </div>
        <div className="actions">
          <span className="grow" />
          <button type="button" className="primary" disabled={!complete || twice} onClick={create}>
            Добавить
          </button>
          <button type="button" onClick={onCancel}>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}

interface ActionSelectProps {
  title: string;
  value: string;
  onChange: (v: string) => void;
}

function ActionSelect({ title, value, onChange }: ActionSelectProps) {
  return (
    <label>
      {title}
      <select
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
        }}
      >
        {refActions.map((a) => (
          <option key={a} value={a}>
            {a || 'RESTRICT'}
          </option>
        ))}
      </select>
    </label>
  );
}
