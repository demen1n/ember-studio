import { describe, expect, test } from 'vitest';

import { boxOf, inBox, step } from './range';

test('a range drawn backwards is the same box', () => {
  expect(boxOf({ from: { row: 5, col: 3 }, to: { row: 2, col: 4 } })).toEqual({
    top: 2,
    bottom: 5,
    left: 3,
    right: 4,
  });
});

test.each([
  [{ row: 2, col: 1 }, true],
  [{ row: 900, col: 2 }, true],
  [{ row: 1, col: 1 }, false],
  [{ row: 2, col: 3 }, false],
])('%o in a box to the end', (pos, want) => {
  expect(inBox({ top: 2, bottom: Infinity, left: 1, right: 2 }, pos)).toBe(want);
});

describe('step in 10 × 4', () => {
  test.each([
    ['ArrowDown', false, { row: 6, col: 2 }],
    ['ArrowUp', true, { row: 0, col: 2 }],
    ['ArrowRight', true, { row: 5, col: 3 }],
    ['ArrowLeft', false, { row: 5, col: 1 }],
    ['Enter', false, undefined],
  ])('%s, far: %s', (key, far, want) => {
    expect(step({ row: 5, col: 2 }, key, 10, 4, far)).toEqual(want);
  });

  test('stays inside', () => {
    expect(step({ row: 9, col: 3 }, 'ArrowDown', 10, 4, false)).toEqual({ row: 9, col: 3 });
  });
});
