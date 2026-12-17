import { expect, test } from 'vitest';

import { api } from '../../wailsjs/go/models';
import { lookupDoc, lookupKey, lookupsOf, picked } from './lookup';

const kind = { table: 'KINDS', columns: [{ index: 1, ref: 'ID' }] };
const part = {
  table: 'PARTS',
  columns: [
    { index: 2, ref: 'A' },
    { index: 1, ref: 'B' },
  ],
};
const src = api.DataSource.createFrom({ columns: [], lookups: [kind, part] });

test.each([
  [0, []],
  [1, ['KINDS', 'PARTS']],
  [2, ['PARTS']],
])('lookupsOf column %i', (col, want) => {
  expect(lookupsOf(src, col).map((l) => l.table)).toEqual(want);
});

test('lookupDoc is not a tab of the editor', () => {
  expect(lookupDoc('sql1/q2')).toBe('sql1:q2-lookup');
});

test('lookupKey takes the cells by the referenced columns', () => {
  expect(lookupKey(api.Lookup.createFrom(part), [1, 'x', 5])).toEqual([
    { column: 'A', value: '5' },
    { column: 'B', value: 'x' },
  ]);
  expect(lookupKey(api.Lookup.createFrom(part), [1, null, undefined])).toEqual([
    { column: 'A', value: null },
    { column: 'B', value: null },
  ]);
});

test('picked fills every column of the key', () => {
  const row = ['title', 'b', 7];
  expect(picked(api.Lookup.createFrom(part), ['TITLE', 'B', 'A'], row)).toEqual([
    [2, 7],
    [1, 'b'],
  ]);
});
