import type { ReactNode } from 'react';

import { GridFontControl } from '../results/GridFontControl';
import type { ColumnTotal } from '../results/totals';
import type { DataExport } from './useDataExport';
import type { DataEditor } from './DataGrid';

// TotalsView is the totals row of the data tab of a table.
export interface TotalsView {
  on: boolean;
  busy: boolean;
  error: string;
  columns?: ColumnTotal[];
  onToggle: () => void;
}

interface DataFooterProps {
  ed: DataEditor;
  txOpen?: boolean;
  totals?: TotalsView;
  count?: ReactNode;
  copied: ReactNode; // what went on the clipboard
  exporter?: DataExport;
}

// DataFooter tells how many rows are read, reads more and turns totals on.
export function DataFooter({ ed, txOpen, totals, count, copied, exporter }: DataFooterProps) {
  return (
    <div className="flat query-grid-footer">
      Строк: {ed.rows.filter((r) => r.orig).length}
      {ed.more && !ed.reading && (
        <>
          <span className="muted">есть ещё</span>
          <button
            type="button"
            disabled={ed.busy || txOpen === false}
            title={txOpen === false ? 'Транзакция завершена: перечитайте данные' : undefined}
            onClick={() => void ed.readAll()}
          >
            Загрузить все
          </button>
        </>
      )}
      {ed.reading && (
        <>
          Чтение…
          <button type="button" onClick={ed.stopReading}>
            Прервать
          </button>
        </>
      )}
      {count}
      {totals?.on && totals.busy && <span>Итоги считаются…</span>}
      {totals?.on && totals.error && <span className="status-error">{totals.error}</span>}
      {copied}
      {exporter?.note.text && (
        <span
          className={`message${exporter.note.failed ? ' failed' : ''}`}
          role={exporter.note.failed ? 'alert' : 'status'}
          title={exporter.note.text}
        >
          {exporter.note.text}
        </span>
      )}
      <span className="grow" />
      {exporter?.running && (
        <button type="button" onClick={exporter.stop}>
          Прервать
        </button>
      )}
      {exporter &&
        !exporter.running &&
        (['csv', 'xlsx'] as const).map((f) => (
          <button
            key={f}
            type="button"
            title={`Сохранить в ${f.toUpperCase()} все строки с этим отбором и порядком. Несохранённые правки в файл не попадут`}
            onClick={() => void exporter.start(f)}
          >
            {f.toUpperCase()}
          </button>
        ))}
      {totals && (
        <button
          type="button"
          className={totals.on ? 'active' : ''}
          title="Итоги по всем строкам с этим отбором, считает сервер. Несохранённые правки не учитываются"
          onClick={totals.onToggle}
        >
          Σ Итоги
        </button>
      )}
      <GridFontControl />
    </div>
  );
}
