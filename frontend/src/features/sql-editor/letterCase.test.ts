import { expect, test } from 'vitest';

import { changeCase } from './letterCase';

// The selection is marked with [[ and ]].
const apply = (marked: string, upper: boolean) => {
  const start = marked.indexOf('[[');
  const end = marked.indexOf(']]') - 2;
  return changeCase(marked.replace('[[', '').replace(']]', ''), start, end, upper);
};

test.each([
  ['words', '[[select Id from T$a]]', 'SELECT ID FROM T$A'],
  ['a part of the text', 'select [[id, na]]me', 'ID, NA'],
  ['cyrillic', '[[поле]]', 'ПОЛЕ'],
  ['string', "[[a = 'it''s b' or c]]", "A = 'it''s b' OR C"],
  ['quoted name', '[[a."My ""x"" name".b]]', 'A."My ""x"" name".B'],
  ['line comment', "[[a -- it's b\r\nc]]", "A -- it's b\r\nC"],
  ['block comment', "[[a /* b\n' */ c]]", "A /* b\n' */ C"],
  ['comment marks in a string', "[[a '--' b '/*' c]]", "A '--' B '/*' C"],
  ['q-string in brackets', "[[a q'{it's}' b]]", "A q'{it's}' B"],
  ['q-string with a letter', "[[a q'!it's!' b]]", "A q'!it's!' B"],
  ['name ending with q before a string', "[[seq'a' b]]", "SEQ'a' B"],
  ['begins inside a comment', '/* a [[b */ c]]', 'b */ C'],
  ['begins inside a string', "'a [[b' c]]", "b' C"],
  ['ends inside a string', "[[a 'b]] c' d", "A 'b"],
  ['inside a comment only', '/* a [[b]] c */ d', 'b'],
  ['begins right after a string', "'a'[[ b]] c", ' B'],
  ['unclosed string', "[[a 'b\nc]]", "A 'b\nc"],
  ['minus and slash', '[[a - b / c]]', 'A - B / C'],
])('upper case: %s', (_, marked, want) => {
  expect(apply(marked, true)).toBe(want);
});

test('lower case', () => {
  expect(apply('[[SELECT \'ABC\', "Id" FROM T -- ALL]]', false)).toBe(
    'select \'ABC\', "Id" from t -- ALL',
  );
});
