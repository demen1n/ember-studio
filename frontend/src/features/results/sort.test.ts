import { expect, test } from 'vitest';

import { sortRows } from './sort';

const order = (type: string, values: unknown[], desc = false) =>
  sortRows(
    values.map((v) => [v]),
    values.map((_, i) => i),
    [{ col: 0, desc }],
    [type],
  ).map((i) => values[i]);

test.each([
  ['LONG', [10, 9, null, -1], [null, -1, 9, 10]],
  [
    'INT64',
    ['9007199254740993', '9007199254740992', '10'],
    ['10', '9007199254740992', '9007199254740993'],
  ],
  ['VARYING', ['яблоко', 'Ёлка', 'ель', 'Арбуз'], ['Арбуз', 'Ёлка', 'ель', 'яблоко']],
  ['DATE', ['2024-02-01', '2023-12-31'], ['2023-12-31', '2024-02-01']],
  ['BOOLEAN', [true, null, false], [null, false, true]],
])('%s goes up', (type, values, want) => {
  expect(order(type, values)).toEqual(want);
});

test('down puts NULL last', () => {
  expect(order('LONG', [1, null, 2], true)).toEqual([2, 1, null]);
});

test('equal rows go by the next column, then as they were', () => {
  const rows = [
    ['b', 1],
    ['a', 2],
    ['b', 0],
    ['a', 2],
  ];
  const by = [
    { col: 0, desc: false },
    { col: 1, desc: true },
  ];
  expect(sortRows(rows, [0, 1, 2, 3], by, ['TEXT', 'LONG'])).toEqual([1, 3, 0, 2]);
});
