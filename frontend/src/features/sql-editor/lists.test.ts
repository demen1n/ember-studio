import { expect, test } from 'vitest';

import { joinLines, splitIndent, splitItems, splitList } from './lists';

test.each<[string, string, string[]]>([
  ['plain', 'a, b ,c', ['a', 'b', 'c']],
  ['parentheses', 'coalesce(a, f(b, c)), d', ['coalesce(a, f(b, c))', 'd']],
  ['string', "'a,b', c", ["'a,b'", 'c']],
  ['doubled quote in a string', "'it''s, ok', c", ["'it''s, ok'", 'c']],
  ['quoted name', '"A,B", c', ['"A,B"', 'c']],
  ['parenthesis in a string', "'(', b", ["'('", 'b']],
  ['extra closing parenthesis', 'a), b', ['a)', 'b']],
  ['empty items', 'a,, b,', ['a', 'b']],
  ['nothing', '  ', []],
])('splitItems: %s', (_, text, want) => {
  expect(splitItems(text)).toEqual(want);
});

test('splitList puts an item a line', () => {
  expect(splitList('a, b, c', '  ')).toBe('a,\n  b,\n  c');
  expect(splitList('a', '  ')).toBe('a');
});

test.each([
  ['a,\nb\nc', 'a, b, c'],
  ['a,\r\n  b,\r\n\r\n  c,', 'a, b, c,'],
  ['a', 'a'],
  ['', ''],
])('joinLines %j', (text, want) => {
  expect(joinLines(text)).toBe(want);
});

test('joinLines undoes splitList', () => {
  const list = "a, f(b, c), 'd,e'";
  expect(joinLines(splitList(list, '       '))).toBe(list);
});

test.each([
  ['  a, b', 1, '  '], // from the start of the line
  ['  a, b', 3, '  '], // from the start of its text
  ['select a, b', 8, '       '], // inside: aligned with the first item
  ['\ta, b', 2, '\t'],
  ['a, b', 1, ''],
])('splitIndent %j at column %i', (line, column, want) => {
  expect(splitIndent(line, column)).toBe(want);
});
