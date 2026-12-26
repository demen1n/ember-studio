import type { ReactNode } from 'react';

import { GridFontControl } from '../results/GridFontControl';
import type { ColumnTotal } from '../results/totals';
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
}

// DataFooter tells how many rows are read, reads more and turns totals on.
export function DataFooter({ ed, txOpen, totals, count, copied }: DataFooterProps) {
  return (
    <div className="flat query-grid-footer">
      Строк: {ed.rows.filter((r) => r.orig).length}
      {ed.more && !ed.reading && (
        <>
          <button
            type="button"
            disabled={ed.busy || txOpen === false}
            title={txOpen === false ? 'Транзакция завершена: перечитайте данные' : undefined}
            onClick={ed.fetchMore}
          >
            Ещё 200
          </button>
          <button
            type="button"
            disabled={ed.busy || txOpen === false}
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
      <span className="grow" />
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
