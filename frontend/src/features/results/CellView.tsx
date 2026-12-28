import type { CustomCellRendererProps } from 'ag-grid-react';

import { type BlobRef, type FileRef, isBlobRef, isFileRef, type Row, sizeText } from './blob';
import { groupThousands } from './numbers';

export interface CellViewProps extends CustomCellRendererProps<Row> {
  onBlob: (row: number, col: number, ref: BlobRef | FileRef) => void;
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
  if (isBlobRef(value) || isFileRef(value)) {
    const label = isFileRef(value)
      ? `[файл ${value.name}, ${sizeText(value.size)}]`
      : value.blob === 'text'
        ? `${value.preview ?? ''}… [${sizeText(value.size)}]`
        : `[BLOB ${sizeText(value.size)}]`;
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
