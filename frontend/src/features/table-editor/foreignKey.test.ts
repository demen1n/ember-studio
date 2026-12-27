import { expect, test } from 'vitest';

import { findTables, fits, pairColumns, targetKeys, typeGroup } from './foreignKey';
import { blankColumn, blankType, type Column, type Table, type TypeSpec } from './model';

const type = (name: string, patch: Partial<TypeSpec> = {}): TypeSpec => ({
  ...blankType(),
  name,
  ...patch,
});
const column = (t: TypeSpec, patch: Partial<Column> = {}): Column => ({
  ...blankColumn('C'),
  type: t,
  ...patch,
});

const tables = ['ADDRESS', 'CUSTOMER', 'CUSTOMER_ADDRESS', 'GOODS', 'ORDERS', 'REF_CUSTOMER'];

test.each([
  ['CUSTOMER_ID', '', ['CUSTOMER', 'REF_CUSTOMER', 'CUSTOMER_ADDRESS']],
  ['ID_ORDER', '', ['ORDERS']],
  ['MAIN_CUSTOMER_ID', '', ['CUSTOMER']],
  ['CUSTOMER_ID', 'goo', ['GOODS']],
  ['X', 'customer', ['CUSTOMER', 'CUSTOMER_ADDRESS', 'REF_CUSTOMER']],
])('findTables: %s, typed "%s"', (col, query, want) => {
  expect(findTables(tables, query, col).slice(0, want.length)).toEqual(want);
});

test('findTables: a name that says nothing keeps the order', () => {
  expect(findTables(tables, '', 'ID')).toEqual(tables);
  expect(findTables(tables, 'zzz', 'ID')).toEqual([]);
});

test.each([
  ['CUSTOMER_ID', ['ID'], ['CUSTOMER_ID']],
  ['ORDER_ID', ['FIRM', 'ID'], ['FIRM', 'ORDER_ID']],
  ['FIRM', ['FIRM', 'ID'], ['FIRM', 'ID']],
  ['X', ['A', 'B'], ['X', '']],
])('pairColumns: %s to (%s)', (col, key, want) => {
  expect(pairColumns(col, ['ID', 'FIRM', 'ORDER_ID', 'CUSTOMER_ID', 'X'], key)).toEqual(want);
});

test('targetKeys: the primary key first', () => {
  const t: Table = {
    name: 'T',
    temporary: '',
    security: '',
    columns: [],
    primaryKey: { name: 'PK', columns: ['A', 'B'] },
    uniques: [{ name: 'UQ', columns: ['C'] }],
    foreignKeys: null,
    checks: null,
    indices: null,
    description: '',
  };
  expect(targetKeys(t).map((k) => k.title)).toEqual(['A, B — PRIMARY KEY', 'C — UNIQUE']);
  expect(targetKeys({ ...t, primaryKey: null, uniques: null })).toEqual([]);
});

// The groups as Firebird 5.0 has them.
test.each([
  [type('SMALLINT'), type('INTEGER'), true],
  [type('INTEGER'), type('BIGINT'), false],
  [type('INTEGER'), type('NUMERIC', { precision: 9, scale: 2 }), true],
  [type('INTEGER'), type('DOUBLE PRECISION'), true],
  [type('BIGINT'), type('NUMERIC', { precision: 18 }), true],
  [type('BIGINT'), type('INT128'), false],
  [type('INT128'), type('NUMERIC', { precision: 30, scale: 2 }), true],
  [type('DECFLOAT', { precision: 16 }), type('DECFLOAT', { precision: 34 }), true],
  [type('VARCHAR', { length: 10 }), type('CHAR', { length: 20 }), true],
  [type('VARCHAR', { length: 10 }), type('VARCHAR', { length: 10, charset: 'WIN1251' }), false],
  [type('VARCHAR', { length: 10 }), type('VARCHAR', { length: 10, charset: 'UTF8' }), true],
  [type('DATE'), type('TIMESTAMP'), false],
])('types: %o and %o', (a, b, want) => {
  expect(typeGroup(a, 'UTF8') === typeGroup(b, 'UTF8')).toBe(want);
});

test('fits: declared collations must be the same', () => {
  const t = type('VARCHAR', { length: 10 });
  const ci = column(t, { collation: 'UNICODE_CI' });
  expect(fits(column(t), ci, 'UTF8')).toBe(false);
  expect(fits(ci, ci, 'UTF8')).toBe(true);
  expect(fits(column(t, { domain: 'D' }), ci, 'UTF8')).toBe(true);
});
