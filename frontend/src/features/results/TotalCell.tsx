import type { CustomCellRendererProps } from 'ag-grid-react';

import type { Row } from './blob';
import { groupThousands } from './numbers';
import type { TotalFn } from './totals';

const labels: Record<TotalFn, string> = {
  sum: 'SUM',
  avg: 'AVG',
  min: 'MIN',
  max: 'MAX',
  count: 'COUNT',
};

export interface TotalCellParams {
  fns: TotalFn[];
  fn: TotalFn;
  numeric: boolean;
  onFn: (fn: TotalFn) => void;
}

// TotalCell is a cell of the totals row: which total of the column, and it.
export function TotalCell(p: CustomCellRendererProps<Row> & TotalCellParams) {
  // valueFormatted: minimum and maximum of dates in the date format.
  const v = (p.valueFormatted ?? p.value) as string | null | undefined;
  return (
    <span className="cell-total">
      {p.fns.length > 1 ? (
        <select
          value={p.fn}
          onChange={(e) => {
            p.onFn(e.target.value as TotalFn);
          }}
        >
          {p.fns.map((f) => (
            <option key={f} value={f}>
              {labels[f]}
            </option>
          ))}
        </select>
      ) : (
        <span className="muted">{labels[p.fn]}</span>
      )}
      <span className="value" title={v ?? undefined}>
        {v === null && <span className="cell-null">&lt;null&gt;</span>}
        {typeof v === 'string' && (p.numeric || p.fn === 'count' ? groupThousands(v) : v)}
      </span>
    </span>
  );
}
