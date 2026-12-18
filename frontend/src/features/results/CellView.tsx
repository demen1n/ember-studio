import type { CustomCellRendererProps } from 'ag-grid-react';

import { isBlobRef, type BlobRef, type Row } from './blob';
import { groupThousands } from './numbers';

function size(n: number): string {
  if (n < 1024) {
    return `${String(n)} Б`;
  }
  if (n < 1024 * 1024) {
    return `${(n / 1024).toFixed(1)} КБ`;
  }
  return `${(n / 1024 / 1024).toFixed(1)} МБ`;
}

export interface CellViewProps extends CustomCellRendererProps<Row> {
  onBlob: (row: number, col: number, ref: BlobRef) => void;
  col: number;
  numeric?: boolean; // group thousands
}

// CellView shows NULL explicitly, numbers with thousands separators, BLOB
// references as buttons and the rest as the column formats it (dates).
export function CellView({ value, valueFormatted, node, onBlob, col, numeric }: CellViewProps) {
  if (value === null) {
    return <span className="cell-null">&lt;null&gt;</span>;
  }
  if (value === undefined) {
    return null;
  }
  if (isBlobRef(value)) {
    const label =
      value.blob === 'text'
        ? `${value.preview ?? ''}… [${size(value.size)}]`
        : `[BLOB ${size(value.size)}]`;
    return (
      <button
        type="button"
        className="cell-blob"
        onClick={() => {
          onBlob(node.rowIndex ?? 0, col, value);
        }}
      >
        {label}
      </button>
    );
  }
  if (numeric && (typeof value === 'number' || typeof value === 'string')) {
    return <>{groupThousands(value)}</>;
  }
  return <>{valueFormatted ?? String(value)}</>;
}
