import { expect, test } from 'vitest';

import { fuzzyMatch } from './fuzzy';

test.each([
  ['CUSTOMER_ORDERS', 'cstord', true],
  ['CUSTOMER_ORDERS', 'ORDERS', true],
  ['CUSTOMER_ORDERS', 'ordcst', false], // the order matters
  ['AB', 'abb', false], // each character once
  ['Заказы', 'ЗКЗ', true],
  ['ANY', '', true],
  ['', 'a', false],
])('fuzzyMatch %j, %j', (text, query, want) => {
  expect(fuzzyMatch(text, query)).toBe(want);
});
