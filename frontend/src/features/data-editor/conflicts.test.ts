import { expect, test } from 'vitest';

import { api } from '../../wailsjs/go/models';
import { type Conflict, conflictsOf, resolve } from './conflicts';
import type { DataRow } from './model';

const src = api.DataSource.createFrom({
  columns: [
    { field: 'ID', key: true, editable: true },
    { field: 'NAME', key: false, editable: true },
    { field: 'PRICE', key: false, editable: true },
  ],
});
const row: DataRow = { id: 'r1', orig: [7, 'a', '1.00'], cur: [7, 'b', '3.00'], deleted: false };
const conflict: Conflict = {
  rowId: 'r1',
  title: 'ID = 7',
  deleted: false,
  cells: [{ col: 2, name: 'PRICE', was: '1.00', now: '2.00', mine: '3.00' }],
};

test('conflictsOf finds the row and the cells of an edit', () => {
  const other: DataRow = { id: 'r0', orig: [1, 'x', null], cur: [1, 'y', null], deleted: false };
  const found = [{ edit: 1, now: [{ column: 'PRICE', value: '2.00' }] }];
  expect(conflictsOf(found, [0, 1], [other, row], src)).toEqual([conflict]);
});

test('conflictsOf: a value that became NULL', () => {
  const [c] = conflictsOf([{ edit: 0, now: [{ column: 'PRICE' }] }], [0], [row], src);
  expect(c?.cells[0]?.now).toBeNull();
});

test.each<[string, boolean, boolean, Partial<DataRow>]>([
  ['mine', false, true, { orig: [7, 'a', '2.00'], cur: [7, 'b', '3.00'], deleted: false }],
  ['theirs', false, false, { orig: [7, 'a', '2.00'], cur: [7, 'b', '2.00'], deleted: false }],
  ['delete anyway', true, true, { orig: [7, 'a', '2.00'], cur: [7, 'b', '2.00'], deleted: true }],
  ['do not delete', true, false, { orig: [7, 'a', '2.00'], cur: [7, 'b', '2.00'], deleted: false }],
])('resolve: %s', (_name, deleted, mine, want) => {
  expect(resolve({ ...row, deleted }, { ...conflict, deleted }, mine)).toEqual({ ...row, ...want });
});
