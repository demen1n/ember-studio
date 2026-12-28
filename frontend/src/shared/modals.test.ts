import { expect, test } from 'vitest';

import { nextFocus } from './modals';

test.each([
  [3, 0, false, undefined],
  [3, 2, false, 0],
  [3, 0, true, 2],
  [3, 1, true, undefined],
  [3, -1, false, 0],
  [3, -1, true, 2],
  [1, 0, false, 0],
  [0, -1, false, undefined],
])('Tab in a dialog of %i from %i, back %s', (n, at, back, want) => {
  expect(nextFocus(n, at, back)).toBe(want);
});
