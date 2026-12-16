import { expect, test } from 'vitest';

import { ageText, stateText } from './format';

test.each([
  [-5, '0 с'], // the clocks differ
  [59, '59 с'],
  [60, '01:00'],
  [725, '12:05'],
  [11220, '3:07:00'],
  [187800, '2 д 04:10:00'],
])('ageText %i', (seconds, want) => {
  expect(ageText(seconds)).toBe(want);
});

test('stateText shows an unknown state as its number', () => {
  expect(stateText(1)).toBe('работает');
  expect(stateText(7)).toBe('7');
});
