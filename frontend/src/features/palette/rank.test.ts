import { expect, test } from 'vitest';

import { best, type Entry, score } from './rank';

const entry = (label: string, last = false): Entry => ({
  key: label,
  label,
  detail: '',
  last,
  run: () => undefined,
});

test.each([
  ['CLIENTS', 'clients', 0],
  ['CLIENTS_BIU', 'clients', 1],
  ['GET_CLIENT', 'client', 2],
  ['XCLIENT_CLIENT', 'client', 2], // the later place begins a word
  ['SUBCLIENT', 'client', 3],
  ['ORDER_LINE', 'clie', undefined],
  ['CREATE_LINE', 'cln', 4],
  ['PK_UTIL.LOG_IT', 'log', 2],
  ['Сравнить структуру', 'срав', 1],
])('score %s, %s', (text, query, want) => {
  expect(score(text, query)).toBe(want);
});

test('best: the closest first, then the shorter, system objects last', () => {
  const list = ['CLIENT_HISTORY', 'GET_CLIENT', 'CLIENT', 'CLIENTS', 'ORDERS'].map((l) => entry(l));
  const got = best([entry('CLIENT$SYS', true), ...list], ' client ', 10).map((e) => e.label);
  expect(got).toEqual(['CLIENT', 'CLIENTS', 'CLIENT_HISTORY', 'GET_CLIENT', 'CLIENT$SYS']);
});

test('best: without a query everything but system objects, up to the limit', () => {
  const got = best([entry('RDB$X', true), entry('B'), entry('A'), entry('C')], '', 2);
  expect(got.map((e) => e.label)).toEqual(['B', 'A']);
});
