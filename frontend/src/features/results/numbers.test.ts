import { describe, expect, test } from 'vitest';

import { groupThousands, isNumericType } from './numbers';

describe('groupThousands', () => {
  test.each<[number | string, string]>([
    [0, '0'],
    [999, '999'],
    [1000, '1 000'],
    ['-1234567.50', '-1 234 567.50'],
    ['0.1234567', '0.1234567'], // the fraction is not grouped
    [
      '170141183460469231731687303715884105727',
      '170 141 183 460 469 231 731 687 303 715 884 105 727',
    ],
    ['1.5E+20', '1.5E+20'],
    ['NaN', 'NaN'],
    ['', ''],
    ['12 345', '12 345'],
  ])('%j', (value, want) => {
    expect(groupThousands(value).replaceAll(' ', ' ')).toBe(want);
  });

  test('separates with a narrow no-break space', () => {
    expect(groupThousands(1000)).toBe('1 000');
  });
});

test.each([
  ['LONG', true],
  ['DECFLOAT(34)', true],
  ['VARYING', false],
  ['BOOLEAN', false],
  ['', false],
])('isNumericType %j', (type, want) => {
  expect(isNumericType(type)).toBe(want);
});
