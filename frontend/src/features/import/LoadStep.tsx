import { useState } from 'react';

import { MapNotes } from './MapNotes';
import type { LoadOptions } from './model';

interface LoadStepProps {
  options: LoadOptions;
  mapped: string[]; // loaded fields, the choice of MATCHING
  sql: string;
  prod: boolean;
  table: string;
  warnings: string[]; // of the mapping, they block the load
  hints: string[];
  onChange: (o: LoadOptions) => void;
  onStart: (dryRun: boolean) => void;
}

// LoadStep sets how rows are loaded and starts the load.
export function LoadStep(props: LoadStepProps) {
  const { options: o, mapped, sql, prod, table, warnings, hints, onChange, onStart } = props;
  const blocked = warnings.length > 0 || sql === '';
  const [confirming, setConfirming] = useState(false);
  const set = (patch: Partial<LoadOptions>) => {
    onChange({ ...o, ...patch });
  };
  const toggleMatch = (f: string) => {
    set({ match: o.match.includes(f) ? o.match.filter((x) => x !== f) : [...o.match, f] });
  };
  // Clearing the table and loads into production are confirmed first.
  const load = () => {
    if (prod || o.clear) {
      setConfirming(true);
      return;
    }
    onStart(false);
  };

  return (
    <div className="import-load">
      <div className="te-form">
        <label>
          режим{' '}
          <select
            value={o.mode}
            onChange={(e) => {
              set({ mode: e.target.value === 'merge' ? 'merge' : 'insert' });
            }}
          >
            <option value="insert">INSERT</option>
            <option value="merge">UPDATE OR INSERT … MATCHING</option>
          </select>
        </label>
        {o.mode === 'merge' && (
          <div className="chips">
            MATCHING:
            {mapped.map((f) => (
              <label key={f} className="chip">
                <input
                  type="checkbox"
                  checked={o.match.includes(f)}
                  onChange={() => {
                    toggleMatch(f);
                  }}
                />{' '}
                {f}
              </label>
            ))}
          </div>
        )}
        <label>
          даты{' '}
          <select
            value={o.dateOrder}
            onChange={(e) => {
              set({ dateOrder: e.target.value === 'MDY' ? 'MDY' : 'DMY' });
            }}
          >
            <option value="DMY">31.12.2024 (день, месяц, год)</option>
            <option value="MDY">12/31/2024 (месяц, день, год)</option>
          </select>
          <span className="muted"> ISO 2024-12-31 и 20241231 читаются всегда</span>
        </label>
        <label>
          числа{' '}
          <select
            value={o.decimalComma ? 'comma' : 'point'}
            onChange={(e) => {
              set({ decimalComma: e.target.value === 'comma' });
            }}
          >
            <option value="comma">1 234,56 (запятая)</option>
            <option value="point">1234.56 (точка)</option>
          </select>
        </label>
        <label>
          <input
            type="checkbox"
            checked={o.emptyNull}
            onChange={(e) => {
              set({ emptyNull: e.target.checked });
            }}
          />{' '}
          пустая строка — NULL
        </label>
        <label title="DELETE FROM в транзакции первой пачки: пробный прогон и ошибка в первой пачке её откатывают">
          <input
            type="checkbox"
            checked={o.clear}
            onChange={(e) => {
              set({ clear: e.target.checked });
            }}
          />{' '}
          <span className={o.clear ? 'status-error' : ''}>
            Очистить таблицу перед загрузкой (удалить все строки)
          </span>
        </label>
        <label>
          <input
            type="checkbox"
            checked={o.continueOnError}
            onChange={(e) => {
              set({ continueOnError: e.target.checked });
            }}
          />{' '}
          не останавливаться на ошибках, ошибочные строки — в отчёт
        </label>
        <label>
          COMMIT каждые{' '}
          <input
            type="number"
            min={1}
            className="import-num"
            value={o.batchSize}
            onChange={(e) => {
              set({ batchSize: Math.max(1, Number(e.target.value)) });
            }}
          />{' '}
          строк
        </label>
      </div>
      <pre className="te-script">{sql}</pre>
      <MapNotes warnings={warnings} hints={hints} />
      {confirming ? (
        <div className="warn-banner import-confirm">
          {o.clear && `Все строки таблицы ${table} будут удалены перед загрузкой. `}
          {prod && 'Загрузка в рабочую базу: строки будут зафиксированы. '}
          <button
            type="button"
            className="danger"
            onClick={() => {
              setConfirming(false);
              onStart(false);
            }}
          >
            Загрузить
          </button>{' '}
          <button
            type="button"
            onClick={() => {
              setConfirming(false);
            }}
          >
            Отмена
          </button>
        </div>
      ) : (
        <div className="toolbar te-actions">
          <button
            type="button"
            disabled={blocked}
            onClick={() => {
              onStart(true);
            }}
            title="Всё в одной транзакции, в конце ROLLBACK"
          >
            Пробный прогон
          </button>
          <button type="button" className="primary" disabled={blocked} onClick={load}>
            Загрузить
          </button>
        </div>
      )}
    </div>
  );
}
