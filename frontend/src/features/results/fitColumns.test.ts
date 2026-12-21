import { expect, test } from 'vitest';

import { tooWide } from './fitColumns';

test.each([
  { name: 'all narrow', cols: [{ key: 'a', width: 80 }], want: [] },
  {
    name: 'only the wide one',
    cols: [
      { key: 'a', width: 80 },
      { key: 'b', width: 900 },
    ],
    want: [{ key: 'b', width: 320 }],
  },
  { name: 'exactly max stays', cols: [{ key: 'a', width: 320 }], want: [] },
])('tooWide: $name', ({ cols, want }) => {
  expect(tooWide(cols)).toEqual(want);
});
