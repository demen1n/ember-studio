import { expect, test } from 'vitest';

import { api, query } from '../../wailsjs/go/models';
import { compareDecimal } from './decimal';
import { type ColumnTotal, serverTotal, totalFns, Totals } from './totals';

const total = (type: string, values: unknown[]): ColumnTotal => {
  const t = new Totals([query.Column.createFrom({ name: 'A', type })]);
  t.take(values.map((v) => [v]));
  return t.result()[0] ?? {};
};

test.each<[string, string, unknown[], ColumnTotal]>([
  [
    'integers',
    'LONG',
    [1, 2, null, 4],
    { sum: '7', avg: '2.333333', min: '1', max: '4', count: '3' },
  ],
  [
    'numeric',
    'INT64',
    ['0.10', '0.20', '-1.05'],
    { sum: '-0.75', avg: '-0.25', min: '-1.05', max: '0.20', count: '3' },
  ],
  [
    'order of numbers, not of text',
    'INT64',
    ['9.50', '10.00'],
    { sum: '19.50', avg: '9.75', min: '9.50', max: '10.00', count: '2' },
  ],
  [
    'past 2^53',
    'INT64',
    ['9007199254740993', 1, '9007199254740992'],
    {
      sum: '18014398509481986',
      avg: '6004799503160662',
      min: '1',
      max: '9007199254740993',
      count: '3',
    },
  ],
  [
    'decfloat',
    'DECFLOAT(34)',
    ['1.5E+3', '2E-2'],
    { sum: '1500.02', avg: '750.01', min: '2E-2', max: '1.5E+3', count: '2' },
  ],
  ['double', 'DOUBLE', [0.1, 0.2], { sum: '0.3', avg: '0.15', min: '0.1', max: '0.2', count: '2' }],
  [
    'not a number',
    'DOUBLE',
    [1, 'NaN'],
    { sum: 'NaN', avg: 'NaN', min: 'NaN', max: 'NaN', count: '2' },
  ],
  ['only NULL', 'LONG', [null], { sum: null, avg: null, min: null, max: null, count: '0' }],
  [
    'dates',
    'DATE',
    ['2024-02-01', null, '2023-12-31'],
    { min: '2023-12-31', max: '2024-02-01', count: '2' },
  ],
  ['text', 'VARYING', ['b', null, ''], { count: '2' }],
  ['blob', 'BLOB', [{ blob: 'text', size: 5000 }, null], { count: '1' }],
])('%s', (_, type, values, want) => {
  expect(total(type, values)).toEqual(want);
});

test('a long sum stays exact', () => {
  const n = 100_000;
  expect(total('INT64', new Array<string>(n).fill('999999999999.99')).sum).toBe(
    '99999999999999000.00',
  );
});

test('take adds only new rows', () => {
  const t = new Totals([query.Column.createFrom({ name: 'A', type: 'LONG' })]);
  t.take([[1]]);
  t.take([[1], [2]]);
  expect(t.result()[0]?.sum).toBe('3');
});

test('compareDecimal tells numbers a double cannot', () => {
  expect(compareDecimal('9007199254740993', '9007199254740992')).toBeGreaterThan(0);
  expect(compareDecimal('1.0', '1.00')).toBe(0);
});

test('the default total comes first', () => {
  expect(totalFns('INT64')[0]).toBe('sum');
  expect(totalFns('VARYING')).toEqual(['count']);
});

test.each<[string, object, ColumnTotal]>([
  [
    'LONG',
    { count: 3, sum: 7, min: 1, max: 4 },
    { count: '3', sum: '7', avg: '2.333333', min: '1', max: '4' },
  ],
  [
    'INT64',
    { count: 2, sum: '110.75', min: '0.25', max: '110.50' },
    { count: '2', sum: '110.75', avg: '55.375', min: '0.25', max: '110.50' },
  ],
  [
    'DOUBLE',
    { count: 2, sum: 0.30000000000000004, min: 0.1, max: 0.2 },
    { count: '2', sum: '0.3', avg: '0.15', min: '0.1', max: '0.2' },
  ],
  [
    'LONG',
    { count: 0, sum: null, min: null, max: null },
    { count: '0', sum: null, avg: null, min: null, max: null },
  ],
  [
    'DATE',
    { count: 1, sum: null, min: '2024-01-02', max: '2024-01-02' },
    { count: '1', min: '2024-01-02', max: '2024-01-02' },
  ],
  ['VARYING', { count: 5, sum: null, min: null, max: null }, { count: '5' }],
])('serverTotal %s %j', (type, t, want) => {
  expect(serverTotal(type, api.ColumnTotals.createFrom(t))).toEqual(want);
});
