import { expect, test } from 'vitest';

import { api } from '../../wailsjs/go/models';
import {
  blankColumn,
  blankType,
  collations,
  type Column,
  columnState,
  fromGo,
  moved,
  sameTable,
  splitNames,
  type Table,
  toGo,
  type TypeSpec,
  stepIn,
  typeText,
  uniqueName,
} from './model';

const column = (patch: Partial<Column> = {}, type: Partial<TypeSpec> = {}): Column => ({
  ...blankColumn('C'),
  ...patch,
  type: { ...blankType(), ...type },
});
const table = (...columns: Column[]): Table => ({
  name: 'T',
  temporary: '',
  security: '',
  columns,
  uniques: null,
  foreignKeys: null,
  checks: null,
  indices: null,
  description: '',
});

test.each<[string, Column]>([
  ['INTEGER', column()],
  ['NUMERIC(15,2)', column({}, { name: 'NUMERIC', precision: 15, scale: 2 })],
  ['DECFLOAT(34)', column({}, { name: 'DECFLOAT', precision: 34 })],
  ['VARCHAR(20)', column({}, { name: 'VARCHAR', length: 20 })],
  ['CHAR(5) WIN1251', column({}, { name: 'CHAR', length: 5, charset: 'WIN1251' })],
  ['BLOB BINARY', column({}, { name: 'BLOB' })],
  ['BLOB TEXT UTF8', column({}, { name: 'BLOB', subType: 'TEXT', charset: 'UTF8' })],
  ['VARCHAR(20)', column({ domain: 'D_NAME' }, { name: 'VARCHAR', length: 20 })],
  ['COMPUTED BY (A + B)', column({ computed: 'A + B', domain: 'D_NAME' })],
])('typeText %s', (want, c) => {
  expect(typeText(c)).toBe(want);
});

test.each<[string, Column, Table | null, string]>([
  ['as on the server', column({ origName: 'C' }), table(column({ origName: 'C' })), ''],
  ['renamed', column({ origName: 'C', name: 'D' }), table(column({ origName: 'C' })), 'changed'],
  ['added', column(), table(column({ origName: 'C' })), 'new'],
  ['in a new table', column({ origName: 'C' }), null, 'new'],
])('columnState: %s', (_, c, base, want) => {
  expect(columnState(c, base)).toBe(want);
});

test('uniqueName takes the first free number', () => {
  expect(uniqueName('COLUMN', [])).toBe('COLUMN1');
  expect(uniqueName('COLUMN', ['COLUMN1', 'COLUMN3'])).toBe('COLUMN2');
});

test.each([
  [0, 2, 'bca'],
  [2, 0, 'cab'],
  [1, 1, 'abc'],
  [5, 0, 'abc'], // no such item
])('moved from %i to %i', (from, to, want) => {
  const list = ['a', 'b', 'c'];
  expect(moved(list, from, to).join('')).toBe(want);
  expect(list.join('')).toBe('abc');
});

test('splitNames', () => {
  expect(splitNames(' A, B ,,C ')).toEqual(['A', 'B', 'C']);
  expect(splitNames('')).toEqual([]);
});

test('collations fall back to the database character set', () => {
  const info = api.TableEditorInfo.createFrom({
    charset: 'WIN1251',
    charsets: [
      { name: 'WIN1251', collations: ['WIN1251', 'PXW_CYRL'] },
      { name: 'UTF8', collations: ['UTF8', 'UNICODE_CI'] },
    ],
  });
  expect(collations(info, blankType())).toEqual(['WIN1251', 'PXW_CYRL']);
  expect(collations(info, { ...blankType(), charset: 'UTF8' })).toEqual(['UTF8', 'UNICODE_CI']);
  expect(collations(info, { ...blankType(), charset: 'NOPE' })).toEqual([]);
});

// An edit undone must not leave the table "changed" because of the trip
// through the generated classes.
test('a table comes back from Go the same', () => {
  const t = table(column({ origName: 'C' }), column({ name: 'D', notNull: true }));
  expect(sameTable(fromGo(toGo(t)), fromGo(toGo(t)))).toBe(true);
  expect(fromGo(toGo(t))).toMatchObject({ name: 'T', columns: [{ name: 'C' }, { name: 'D' }] });
  expect(sameTable(t, { ...t, description: 'x' })).toBe(false);
});

test.each([
  [0, 1, 3, 1],
  [2, 1, 3, undefined],
  [0, -1, 3, undefined],
  [2, -1, 3, 1],
])('stepIn %d by %d of %d', (row, step, count, want) => {
  expect(stepIn(row, step, count)).toBe(want);
});
