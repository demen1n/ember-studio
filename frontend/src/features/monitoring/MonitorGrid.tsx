import type { ColDef, GridApi } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { useRef } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { copyCell } from '../results/copy';

// Constants: a new object on a render makes the grid build its columns again.
const defaultColDef = { resizable: true, sortable: true, filter: true };
const rowSelection = { mode: 'singleRow', checkboxes: false, enableClickSelection: true } as const;

interface MonitorGridProps<T> {
  columns: ColDef<T>[];
  rows: T[];
  onSelect: (id: number | undefined) => void;
}

// MonitorGrid lists objects of a snapshot. Rows are matched by ID, so the
// selection, order and scroll position stay after a refresh.
export function MonitorGrid<T extends { id: number }>(props: MonitorGridProps<T>) {
  const { columns, rows, onSelect } = props;
  const theme = useGridTheme();
  const api = useRef<GridApi<T>>(undefined);
  return (
    <AgGridReact<T>
      localeText={gridLocale}
      theme={theme}
      columnDefs={columns}
      rowData={rows}
      getRowId={(p) => String(p.data.id)}
      defaultColDef={defaultColDef}
      rowSelection={rowSelection}
      onGridReady={(e) => {
        api.current = e.api;
      }}
      onCellKeyDown={copyCell}
      onSelectionChanged={() => {
        onSelect(api.current?.getSelectedRows()[0]?.id);
      }}
    />
  );
}
