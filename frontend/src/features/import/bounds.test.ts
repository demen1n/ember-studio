import { expect, test } from 'vitest';

import { parseBounds, toggleBound } from './bounds';

test.each<[string, number[]]>([
  ['10, 20 35', [10, 20, 35]],
  ['20;10;20', [10, 20]],
  ['0 -3 1.5 x 7', [7]],
  ['', []],
])('parseBounds %j', (text, want) => {
  expect(parseBounds(text)).toEqual(want);
});

test('toggleBound adds in order, by number, and takes away', () => {
  const before = [9, 100];
  expect(toggleBound(before, 20)).toEqual([9, 20, 100]);
  expect(toggleBound(before, 9)).toEqual([100]);
  expect(before).toEqual([9, 100]);
});
