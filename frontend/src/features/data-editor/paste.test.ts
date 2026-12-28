import { expect, test } from 'vitest';

import type { DataRow } from './model';
import { parseClip, pasted, type PasteTarget, planPaste } from './paste';

test.each([
  [
    'a\tb\r\nc\td\r\n',
    [
      ['a', 'b'],
      ['c', 'd'],
    ],
  ],
  ['one', [['one']]],
  [
    'a\t\n\tb',
    [
      ['a', ''],
      ['', 'b'],
    ],
  ],
  ['a\t', [['a', '']]],
  ['"x\ny"\t"say ""hi"""', [['x\ny', 'say "hi"']]],
  ['"not closed\tb', [['"not closed', 'b']]],
  ['"a" b\tc', [['"a" b', 'c']]],
  ['a\n\nb', [['a'], [''], ['b']]],
])('parseClip %j', (text, want) => {
  expect(parseClip(text)).toEqual(want);
});

test.each([
  ['', 'VARYING', null],
  ['1 234,50', 'INT64', '1234.50'],
  ['31.01.2024', 'DATE', '2024-01-31'],
  ['31.01.2024 9:30', 'TIMESTAMP', '2024-01-31 09:30:00.0000'],
  ['завтра', 'DATE', 'завтра'],
  ['ИСТИНА', 'BOOLEAN', true],
  [' text ', 'VARYING', ' text '],
])('pasted %j into %s', (text, type, want) => {
  expect(pasted(text, type)).toBe(want);
});

const row = (id: string): DataRow => ({
  id,
  orig: [1, 'a', 'b'],
  cur: [1, 'a', 'b'],
  deleted: false,
});
const target = (o: Partial<PasteTarget>): PasteTarget => ({
  rows: [row('r0'), row('r1')],
  types: ['LONG', 'VARYING', 'VARYING'],
  order: [0, 2, 1], // the last two are swapped on the screen
  top: 0,
  left: 1,
  bottom: 0,
  right: 1,
  grow: true,
  editable: (_r, col) => col !== 0,
  ...o,
});

test('cells go in the order of the screen, extra rows are new', () => {
  const plan = planPaste(
    [
      ['x', 'y'],
      ['z', 'q'],
    ],
    target({ top: 1 }),
  );
  expect(plan.cells).toEqual([
    { id: 'r1', col: 2, value: 'x' },
    { id: 'r1', col: 1, value: 'y' },
  ]);
  expect(plan.added).toEqual([[undefined, 'q', 'z']]);
});

test('without all the rows read nothing is added', () => {
  const plan = planPaste([['x'], ['y'], ['z']], target({ grow: false }));
  expect([plan.cells.length, plan.added.length, plan.lost]).toEqual([2, 0, 1]);
});

test('a single value fills the chosen cells, but not those that are fixed', () => {
  const plan = planPaste([['x']], target({ left: 0, right: 2, bottom: Infinity }));
  expect(plan.cells).toHaveLength(4);
  expect(plan.skipped).toBe(2);
});
