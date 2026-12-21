import { AgGridReact } from 'ag-grid-react';
import type { ColDef } from 'ag-grid-community';

import { gridLocale, useGridTheme } from '../../app/grid';

export type Row = Record<string, unknown>;

interface ResultGridProps {
  columns: ColDef<Row>[];
  rows: Row[];
}

const defaultColDef: ColDef<Row> = { resizable: true, sortable: true, filter: true };

export function ResultGrid({ columns, rows }: ResultGridProps) {
  const gridTheme = useGridTheme();
  return (
    <AgGridReact<Row>
      localeText={gridLocale}
      theme={gridTheme}
      columnDefs={columns}
      rowData={rows}
      defaultColDef={defaultColDef}
      autoSizeStrategy={{ type: 'fitCellContents' }}
    />
  );
}
