import type { GridApi } from 'ag-grid-community';

// A column wider than this by its content starts at this width: one long
// text must not push the other columns off the screen. It can still be
// dragged wider.
export const maxFitWidth = 320;

export interface ColumnWidth {
  key: string;
  width: number;
}

// tooWide is what fitColumns narrows: the columns over max, at max.
export const tooWide = (cols: ColumnWidth[], max = maxFitWidth): ColumnWidth[] =>
  cols.filter((c) => c.width > max).map((c) => ({ key: c.key, width: max }));

// fitColumns sizes the columns to the header and the rows on screen, no
// wider than maxFitWidth. Columns off screen keep their width: the grid
// measures only what it has drawn.
export function fitColumns(api: GridApi) {
  api.autoSizeAllColumns();
  const cols = (api.getColumns() ?? []).map((c) => ({
    key: c.getColId(),
    width: c.getActualWidth(),
  }));
  const narrow = tooWide(cols);
  if (narrow.length > 0) {
    api.setColumnWidths(narrow.map((c) => ({ key: c.key, newWidth: c.width })));
  }
}

// fitOnFirstData is fitColumns as a grid's onFirstDataRendered.
export const fitOnFirstData = (e: { api: GridApi }) => {
  fitColumns(e.api);
};
