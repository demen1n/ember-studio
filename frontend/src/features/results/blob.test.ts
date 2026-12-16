import { expect, test } from 'vitest';

import { isBlobRef } from './blob';

test.each<[unknown, boolean]>([
  [{ blob: 'text', size: 3 }, true],
  [{ size: 3 }, false],
  [null, false],
  [undefined, false],
  ['blob', false],
])('isBlobRef %j', (value, want) => {
  expect(isBlobRef(value)).toBe(want);
});
