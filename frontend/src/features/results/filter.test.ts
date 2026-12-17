import { expect, test } from 'vitest';

import { type Condition, filterRows, normalize, type Op, opsOf, kindOf, ready } from './filter';

let id = 0;
const cond = (col: number, op: Op, value = '', or = false): Condition => ({
  id: ++id,
  or,
  col,
  op,
  value,
});

const types = ['LONG', 'INT64', 'VARYING', 'DATE', 'TEXT', 'BOOLEAN', 'TIMESTAMP'];
const rows = [
  [1, '10.50', 'Чай', '2024-01-02', 'A  ', true, '2024-01-02 00:00:00.0000'],
  [2, '9.00', 'чайник', '2023-12-31', 'B  ', false, '2024-01-02 10:30:00.0000'],
  [3, null, null, null, null, null, null],
  [10, '-1.00', 'кофе', '2024-02-01', 'A  ', true, '2025-01-01 00:00:00.0000'],
];
const ids = (...conds: Condition[]) =>
  filterRows(rows, ready(conds, types)).map((i) => rows[i]?.[0]);

test.each<[string, Condition[], number[]]>([
  ['number, not text order', [cond(1, 'gt', '9')], [1]],
  ['number with a comma', [cond(1, 'eq', '10,5')], [1]],
  ['negative', [cond(1, 'lt', '0')], [10]],
  ['not equal leaves out NULL', [cond(1, 'ne', '9')], [1, 10]],
  ['contains in any case', [cond(2, 'contains', 'ЧАЙ')], [1, 2]],
  ['starts minds the case', [cond(2, 'starts', 'чай')], [2]],
  ['padded CHAR', [cond(4, 'eq', 'A')], [1, 10]],
  ['date', [cond(3, 'ge', '02.01.2024')], [1, 10]],
  ['a day of a timestamp is its midnight', [cond(6, 'eq', '2024-01-02')], [1]],
  ['timestamp', [cond(6, 'ge', '2024-01-02 10:30')], [2, 10]],
  ['true', [cond(5, 'true')], [1, 10]],
  ['false leaves out NULL', [cond(5, 'false')], [2]],
  ['null', [cond(2, 'null')], [3]],
  ['not null', [cond(2, 'notNull')], [1, 2, 10]],
  ['and', [cond(5, 'true'), cond(0, 'gt', '1')], [10]],
  ['or', [cond(0, 'eq', '1'), cond(0, 'eq', '3', true)], [1, 3]],
  ['and before or', [cond(0, 'eq', '2'), cond(0, 'eq', '3', true), cond(2, 'null')], [2, 3]],
  ['unfinished conditions are skipped', [cond(0, 'eq', 'x'), cond(0, 'eq', '2')], [2]],
])('%s', (_, conds, want) => {
  expect(ids(...conds)).toEqual(want);
});

test.each([
  ['number', '1 000,50', '1000.50'],
  ['number', '1e5', undefined],
  ['date', '31.02.2024', undefined],
  ['date', '2024-2-9', '2024-02-09'],
  ['time', '9:05', '09:05:00.0000'],
  ['time', '25:00', undefined],
  ['timestamp', '1.2.2024 9:05:07.5', '2024-02-01 09:05:07.5000'],
  ['text', ' a', ' a'],
  ['text', '', undefined],
] as const)('normalize %s %j', (kind, value, want) => {
  expect(normalize(kind, value)).toBe(want);
});

test('a BLOB can only be NULL or not', () => {
  expect(opsOf(kindOf('BLOB'))).toEqual(['null', 'notNull']);
});
