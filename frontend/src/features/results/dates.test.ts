import { describe, expect, test } from 'vitest';

import { asDateFormat, hasDate, readDate, showDate } from './dates';

describe('showDate', () => {
  test.each([
    ['2026-09-24', 'dmy', '24.09.2026'],
    ['2026-09-24 10:11:12.0000', 'dmy', '24.09.2026 10:11:12.0000'],
    ['2026-09-24 10:11:12.0000 Europe/Moscow', 'dmy', '24.09.2026 10:11:12.0000 Europe/Moscow'],
    ['2026-09-24', 'iso', '2026-09-24'],
    ['5', 'dmy', '5'], // count of the totals row
    ['', 'dmy', ''],
  ] as const)('%s as %s', (v, f, want) => {
    expect(showDate(v, f)).toBe(want);
  });
});

describe('readDate', () => {
  test.each([
    ['24.09.2026', '2026-09-24'],
    ['1.2.2026', '2026-02-01'],
    ['24.09.2026 10:11:12', '2026-09-24 10:11:12'],
    ['2026-09-24', '2026-09-24'],
    ['today', 'today'],
  ])('%s', (v, want) => {
    expect(readDate(v)).toBe(want);
  });
});

test.each([
  ['DATE', true],
  ['TIMESTAMP', true],
  ['TIMESTAMP WITH TIMEZONE', true],
  ['TIME', false],
  ['VARYING', false],
])('hasDate %s', (type, want) => {
  expect(hasDate(type)).toBe(want);
});

test.each([
  ['iso', 'iso'],
  ['dmy', 'dmy'],
  ['', 'dmy'],
  [undefined, 'dmy'],
])('asDateFormat %s', (v, want) => {
  expect(asDateFormat(v)).toBe(want);
});
