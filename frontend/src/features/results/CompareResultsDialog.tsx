import type { ColDef } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { useMemo, useState } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { useDateFormat } from '../../app/settings';
import { isBlobRef } from './blob';
import { type DateFormat, hasDate, showDate } from './dates';
import {
  type DiffRow,
  diffResults,
  guessKey,
  type ResultData,
  type RowStatus,
  sharedColumns,
} from './diff';
import { fitOnFirstData } from './fitColumns';
import type { KeptResult } from './keptResult';
import { groupThousands, rowsText } from './numbers';

interface CompareResultsDialogProps {
  before: KeptResult;
  after: ResultData;
  onClose: () => void;
}

const statusText: Record<RowStatus, string> = {
  changed: 'изменена',
  removed: 'нет в новом',
  added: 'только в новом',
};
const statuses: RowStatus[] = ['changed', 'removed', 'added'];

function cellText(v: unknown, type: string, numeric: boolean, f: DateFormat): string {
  if (v === null || v === undefined) return '<null>';
  if (isBlobRef(v))
    return v.blob === 'text' ? `${v.preview ?? ''}…` : `[BLOB, байт: ${String(v.size)}]`;
  const s = typeof v === 'string' ? v : JSON.stringify(v);
  if (numeric) return groupThousands(s);
  return hasDate(type) ? showDate(s, f) : s;
}

// CompareResultsDialog shows how a result differs from the one kept before.
export function CompareResultsDialog({ before, after, onClose }: CompareResultsDialogProps) {
  const gridTheme = useGridTheme();
  const dateFormat = useDateFormat();
  const { shared, onlyA, onlyB } = useMemo(
    () => sharedColumns(before.columns, after.columns),
    [before, after],
  );
  const [key, setKey] = useState(() => guessKey(before, after, shared));
  const [hidden, setHidden] = useState<RowStatus[]>([]);
  const diff = useMemo(() => diffResults(before, after, shared, key), [before, after, shared, key]);
  const shown = useMemo(() => diff.rows.filter((r) => !hidden.includes(r.status)), [diff, hidden]);
  const binary = useMemo(
    () => after.rows.some((r) => r.some((v) => isBlobRef(v) && v.blob === 'binary')),
    [after],
  );

  const columnDefs = useMemo<ColDef<DiffRow>[]>(
    () => [
      {
        headerName: 'Строка',
        pinned: 'left',
        valueGetter: (p) => (p.data ? statusText[p.data.status] : ''),
        cellClass: 'cell-rownum',
      },
      ...shared.map((c, i): ColDef<DiffRow> => {
        const text = (v: unknown) => cellText(v, c.type, c.numeric, dateFormat);
        return {
          headerName: c.name,
          colId: String(i),
          type: c.numeric ? 'rightAligned' : undefined,
          valueGetter: ({ data: r }) => {
            if (!r) return '';
            if (r.changed.includes(i)) return `${text(r.a?.[c.a])} → ${text(r.b?.[c.b])}`;
            return text(r.b ? r.b[c.b] : r.a?.[c.a]);
          },
          cellClassRules: { 'cell-changed': (p) => !!p.data?.changed.includes(i) },
        };
      }),
    ],
    [shared, dateFormat],
  );

  const missing = [
    onlyA.length > 0 && `только в запомненном: ${onlyA.join(', ')}`,
    onlyB.length > 0 && `только в новом: ${onlyB.join(', ')}`,
  ].filter(Boolean);

  return (
    <div
      className="modal-backdrop"
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return;
        e.stopPropagation();
        onClose();
      }}
    >
      <div className="modal results-diff" role="dialog" aria-labelledby="results-diff-title">
        <h2 id="results-diff-title">Сравнение результатов</h2>
        <div className="muted">Запомнен: {before.source}</div>
        <div className="results-diff-key">
          <span title="По этим столбцам строки двух результатов находят друг друга">Ключ:</span>
          {shared.map((c, i) => (
            <label key={i}>
              <input
                type="checkbox"
                checked={key.includes(i)}
                onChange={() => {
                  setKey(
                    key.includes(i)
                      ? key.filter((k) => k !== i)
                      : [...key, i].sort((x, y) => x - y),
                  );
                }}
              />{' '}
              {c.name}
            </label>
          ))}
        </div>
        {shared.length === 0 && (
          <div className="status-error">Общих столбцов нет: сравнивать нечего.</div>
        )}
        {shared.length > 0 && key.length === 0 && (
          <div className="muted">
            Ключ не выбран: строки сравниваются целиком, изменённая строка видна как две.
          </div>
        )}
        {diff.ambiguous > 0 && (
          <div className="status-warn">
            Ключ повторяется, строк: {rowsText(diff.ambiguous)}. Они сопоставлены по порядку, это
            может быть неверно: добавьте в ключ столбец.
          </div>
        )}
        {missing.length > 0 && (
          <div className="status-warn">Не сравниваются столбцы — {missing.join('; ')}</div>
        )}
        {binary && <div className="status-warn">Двоичные BLOB сравниваются только по размеру.</div>}
        {shared.length > 0 && (
          <>
            <div className="results-diff-key" role="status">
              {statuses.map((s) => (
                <label key={s}>
                  <input
                    type="checkbox"
                    checked={!hidden.includes(s)}
                    onChange={() => {
                      setHidden(
                        hidden.includes(s) ? hidden.filter((x) => x !== s) : [...hidden, s],
                      );
                    }}
                  />{' '}
                  {statusText[s]}: {rowsText(diff.rows.filter((r) => r.status === s).length)}
                </label>
              ))}
              <span className="muted">совпадает: {rowsText(diff.same)}</span>
            </div>
            <div className="results-diff-grid data-grid">
              <AgGridReact<DiffRow>
                localeText={gridLocale}
                theme={gridTheme}
                columnDefs={columnDefs}
                rowData={shown}
                defaultColDef={{ resizable: true, minWidth: 60 }}
                rowClassRules={{
                  'row-new': (p) => p.data?.status === 'added',
                  'row-deleted': (p) => p.data?.status === 'removed',
                }}
                overlayNoRowsTemplate={
                  diff.rows.length === 0 ? 'Результаты совпадают' : 'Все отличия скрыты'
                }
                onFirstDataRendered={fitOnFirstData}
              />
            </div>
          </>
        )}
        <div className="actions">
          <span className="grow" />
          <button type="button" className="primary" onClick={onClose} autoFocus>
            Закрыть
          </button>
        </div>
      </div>
    </div>
  );
}
