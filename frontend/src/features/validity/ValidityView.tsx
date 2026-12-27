import { useState } from 'react';

import { EmptyState } from '../../shared/EmptyState';
import { LoadError } from '../../shared/LoadError';
import { kindTitles } from '../object-editor/kindTitles';
import { type Row, shown } from './model';
import { RunDialog } from './RunDialog';
import { useValidity } from './useValidity';
import './validity.css';

interface ValidityViewProps {
  connId: string;
  prod: boolean;
  readOnly: boolean;
  onOpenObject: (kind: string, name: string) => void;
}

// ValidityView lists the objects that do not compile and compiles the
// chosen ones again.
export function ValidityView({ connId, prod, readOnly, onOpenObject }: ValidityViewProps) {
  const v = useValidity(connId);
  const [filter, setFilter] = useState('');
  const [onlyBad, setOnlyBad] = useState(true);
  const [chosen, setChosen] = useState<ReadonlySet<string>>(new Set());
  const [asking, setAsking] = useState<{ rows: Row[]; check: boolean }>();

  const { list, progress } = v;
  const rows = shown(v.rows, onlyBad, filter, v.fresh);
  const picked = rows.filter((r) => chosen.has(r.key));
  const all = rows.length > 0 && picked.length === rows.length;
  const pick = (keys: string[], on: boolean) => {
    const next = new Set(chosen);
    for (const k of keys) {
      if (on) next.add(k);
      else next.delete(k);
    }
    setChosen(next);
  };
  const blocked = readOnly || !!progress;

  return (
    <div className="validity-view">
      <div className="toolbar">
        <button
          type="button"
          disabled={blocked || v.rows.length === 0}
          title="Пробная компиляция каждого объекта с откатом"
          onClick={() => {
            if (prod) setAsking({ rows: v.rows, check: true });
            else v.run(v.rows, true);
          }}
        >
          Проверить все
        </button>
        <button
          type="button"
          disabled={blocked || picked.length === 0}
          onClick={() => {
            setAsking({ rows: picked, check: false });
          }}
        >
          Перекомпилировать выбранные…
        </button>
        <input
          type="search"
          aria-label="Фильтр по имени"
          placeholder="Фильтр по имени"
          value={filter}
          onChange={(e) => {
            setFilter(e.target.value);
          }}
        />
        <label className="check">
          <input
            type="checkbox"
            checked={onlyBad}
            onChange={(e) => {
              setOnlyBad(e.target.checked);
            }}
          />
          Только с ошибками
        </label>
        <span className="grow" />
        {progress && (
          <>
            <span className="muted">
              {progress.done} из {progress.total}
            </span>
            <button type="button" onClick={v.cancel}>
              Прервать
            </button>
          </>
        )}
      </div>
      <div className="muted validity-hint">
        {readOnly
          ? 'Подключение только для чтения: видны лишь отметки сервера.'
          : 'Сервер отмечает не все сломанные объекты: например, вызов процедуры со старым числом параметров находит только «Проверить все».'}
      </div>
      {v.result && (
        <div className="validity-hint" role="status">
          {v.result}
        </div>
      )}
      {v.error && <div className="te-blocked">{v.error}</div>}
      {list.error && <LoadError error={list.error} busy={list.busy} onRetry={list.retry} />}
      {!list.value && !list.error && <EmptyState />}
      {list.value && rows.length === 0 && (
        <EmptyState>
          {filter.trim() || !onlyBad ? 'Ничего не найдено' : 'Недействительных объектов не видно'}
        </EmptyState>
      )}
      {rows.length > 0 && (
        <div className="te-scroll">
          <table className="te-grid validity-grid">
            <thead>
              <tr>
                <th>
                  <input
                    type="checkbox"
                    aria-label="Выбрать все"
                    checked={all}
                    onChange={() => {
                      pick(
                        rows.map((r) => r.key),
                        !all,
                      );
                    }}
                  />
                </th>
                <th>Объект</th>
                <th>Тип</th>
                <th>Состояние</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.key}>
                  <td>
                    <input
                      type="checkbox"
                      aria-label={`Выбрать ${r.name}`}
                      checked={chosen.has(r.key)}
                      onChange={(e) => {
                        pick([r.key], e.target.checked);
                      }}
                    />
                  </td>
                  <td>
                    <button
                      type="button"
                      className="link"
                      onClick={() => {
                        onOpenObject(r.kind, r.name);
                      }}
                    >
                      {r.name}
                    </button>
                  </td>
                  <td className="muted">{kindTitles[r.kind] ?? r.kind}</td>
                  <td className={r.bad ? 'validity-bad' : 'muted'}>{r.note}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {asking && (
        <RunDialog
          connId={connId}
          rows={asking.rows}
          check={asking.check}
          prod={prod}
          onRun={() => {
            setAsking(undefined);
            v.run(asking.rows, asking.check);
          }}
          onCancel={() => {
            setAsking(undefined);
          }}
        />
      )}
    </div>
  );
}
