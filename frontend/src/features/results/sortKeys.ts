import type { GridApi } from 'ag-grid-community';

// sortKeys are the columns a grid is ordered by, the first key first.
export function sortKeys<T>(api: GridApi<T>): { colId: string; desc: boolean }[] {
  return api
    .getColumnState()
    .filter((c) => c.sort)
    .sort((a, b) => (a.sortIndex ?? 0) - (b.sortIndex ?? 0))
    .map((c) => ({ colId: c.colId, desc: c.sort === 'desc' }));
}
