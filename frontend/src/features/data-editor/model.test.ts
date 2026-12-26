import { describe, expect, test } from 'vitest';

import { api } from '../../wailsjs/go/models';
import {
  appendRows,
  buildEdits,
  cellChanged,
  type DataRow,
  param,
  rowChanged,
  typed,
  withLinesOf,
} from './model';

const row = (orig: unknown[] | null, cur: unknown[], deleted = false): DataRow => ({
  id: 'r',
  orig,
  cur,
  deleted,
});

// ID is the key, NAME and NOTE can be edited, the last column is computed.
const src = api.DataSource.createFrom({
  columns: [
    { field: 'ID', key: true, editable: true },
    { field: 'NAME', key: false, editable: true },
    { field: 'NOTE', key: false, editable: true },
    { field: '', key: false, editable: false },
  ],
});

test.each<[string, DataRow, boolean]>([
  ['untouched', row([1, 'a'], [1, 'a']), false],
  ['edited', row([1, 'a'], [1, 'b']), true],
  ['cleared to NULL', row([1, 'a'], [1, null]), true],
  ['deleted', row([1, 'a'], [1, 'a'], true), true],
  ['new and empty', row(null, [undefined, undefined]), true],
])('rowChanged: %s', (_, r, want) => {
  expect(rowChanged(r)).toBe(want);
});

test('a cell of a new row is changed once it has a value, NULL too', () => {
  const r = row(null, [undefined, null, '']);
  expect([0, 1, 2].map((i) => cellChanged(r, i))).toEqual([false, true, true]);
});

test.each<[unknown, string | null]>([
  [null, null],
  [undefined, null],
  ['', ''],
  ['1.50', '1.50'],
  [0, '0'],
  [false, 'false'],
  [9007199254740993n, '9007199254740993'],
  [[1, 2], '[1,2]'],
])('param %s', (value, want) => {
  expect(param(value)).toBe(want);
});

describe('buildEdits', () => {
  test('deletes, then updates, then inserts, with the row of each', () => {
    const { edits, index } = buildEdits(
      [
        row(null, [undefined, 'new', undefined, undefined]),
        row([1, 'a', 'x', 9], [1, 'b', 'x', 9]),
        row([2, 'a', 'x', 9], [2, 'a', 'x', 9]),
        row([3, 'a', 'x', 9], [3, 'z', 'x', 9], true),
      ],
      src,
    );
    expect(edits).toEqual([
      {
        op: 'delete',
        key: [{ column: 'ID', value: '3' }],
        values: [],
        was: [
          { column: 'ID', value: 3 },
          { column: 'NAME', value: 'a' },
          { column: 'NOTE', value: 'x' },
        ],
      },
      {
        op: 'update',
        key: [{ column: 'ID', value: '1' }],
        values: [{ column: 'NAME', value: 'b' }],
        was: [{ column: 'NAME', value: 'a' }],
      },
      { op: 'insert', key: [], values: [{ column: 'NAME', value: 'new' }], was: [] },
    ]);
    expect(index).toEqual([3, 1, 0]);
  });

  test('an edited key is found by its old value', () => {
    const { edits } = buildEdits([row([1, 'a', null, 9], [5, 'a', null, 9])], src);
    expect(edits).toEqual([
      {
        op: 'update',
        key: [{ column: 'ID', value: '1' }],
        values: [{ column: 'ID', value: '5' }],
        was: [{ column: 'ID', value: 1 }],
      },
    ]);
  });

  test('leaves out read-only columns, BLOB references and deleted new rows', () => {
    const { edits } = buildEdits(
      [
        row([1, 'a', 'x', 9], [1, 'a', 'x', 10]),
        row([2, 'a', 'x', 9], [2, 'a', { blob: 'text', size: 1 }, 9]),
        row(null, [7, 'a', 'x', undefined], true),
      ],
      src,
    );
    expect(edits).toEqual([]);
  });
});

test('rows read later have the numbers of the server, new rows aside', () => {
  const first = appendRows([], [['a'], ['b']]);
  const added = { id: 'n1', orig: null, cur: [undefined], deleted: false };
  expect(appendRows([...first, added], [['c']]).map((r) => r.id)).toEqual(['r0', 'r1', 'n1', 'r2']);
});

test.each([
  [null, 'VARYING', null], // the Delete key
  ['', 'VARYING', ''],
  ['', 'INT64', null],
  [' ', 'DATE', null],
  ['', 'TIME', null],
  ['1,5', 'INT64', '1.5'],
  ['1 234,50', 'INT64', '1234.50'],
  ['1,5', 'VARYING', '1,5'],
  ['1.234,5', 'INT64', '1.234,5'], // the server refuses it
])('%o typed in a cell of %s', (v, type, want) => {
  expect(typed(v, type)).toBe(want);
});

test.each([
  ['a\r\nb', 'a\nb\nc', 'a\r\nb\r\nc'],
  ['a\nb', 'a\nb\nc', 'a\nb\nc'],
  ['a', 'a\nb', 'a\nb'],
])('%j edited keeps its ends of lines', (before, text, want) => {
  expect(withLinesOf(before, text)).toBe(want);
});
