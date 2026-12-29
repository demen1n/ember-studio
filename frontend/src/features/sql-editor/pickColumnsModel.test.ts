import { expect, test } from 'vitest';

import { columnList, extend, inSpan } from './pickColumnsModel';

test.each([
  ['select t.', 'ID, t.NAME, t.PRICE'],
  ['select t . ', 'ID, t.NAME, t.PRICE'],
  ['select ', 'ID, NAME, PRICE'],
  ['select a.X, "My t".', 'ID, "My t".NAME, "My t".PRICE'],
  ['where new.', 'ID, new.NAME, new.PRICE'],
  ['select т.', 'ID, т.NAME, т.PRICE'],
])('columns after %j', (before, want) => {
  expect(columnList(before, ['ID', 'NAME', 'PRICE'])).toBe(want);
});

const three = (i: number) => i >= 0 && i < 3;

test.each([
  ['down', { anchor: 0, focus: 0 }, 1, { anchor: 0, focus: 1 }],
  ['down at the end', { anchor: 0, focus: 2 }, 1, { anchor: 0, focus: 2 }],
  ['back', { anchor: 0, focus: 2 }, -1, { anchor: 0, focus: 1 }],
  ['up over the anchor', { anchor: 1, focus: 1 }, -1, { anchor: 1, focus: 0 }],
  ['up at the top', { anchor: 1, focus: 0 }, -1, { anchor: 1, focus: 0 }],
] as const)('the span goes %s', (_, span, by, want) => {
  expect(extend(span, by, three)).toEqual(want);
});

test('the span has both of its ends', () => {
  expect([0, 1, 2, 3].filter((i) => inSpan({ anchor: 2, focus: 1 }, i))).toEqual([1, 2]);
});
