import { expect, test } from 'vitest';

import { fitting, problem, toMonaco } from './model';

test.each([
  ['places', 'select $1 from ${2:goods}$0', 'select $1 from ${2:goods}$0'],
  ['system names', 'from RDB$DATABASE, rdb$1', 'from RDB\\$DATABASE, rdb\\$1'],
  ['names that Monaco knows', '$TM_FILENAME ${CLIPBOARD}', '\\$TM_FILENAME \\${CLIPBOARD}'],
  ['a backslash', "'\\n'", "'\\\\n'"],
  ['a dollar alone', 'a $', 'a \\$'],
])('toMonaco: %s', (_name, text, want) => {
  expect(toMonaco(text)).toBe(want);
});

const list = [
  { name: 'selall', text: 'x' },
  { name: 'Sum', text: 'y' },
];

test.each([
  ['s', ' ', ['selall', 'Sum']],
  ['SU', ' ', ['Sum']],
  ['', ' ', []],
  ['s', '.', []],
  ['s', ':', []],
  ['x', ' ', []],
])('fitting: %j after %j', (word, before, want) => {
  expect(fitting(list, word, before).map((s) => s.name)).toEqual(want);
});

test.each([
  ['fine', list, ''],
  ['nothing', [], ''],
  ['no name', [{ name: '', text: 'x' }], 'У сниппета нет сокращения'],
  ['a bad name', [{ name: '1 a', text: 'x' }], /только буквы/],
  ['no text', [{ name: 'a', text: ' ' }], /нет текста/],
  ['a repeated one', [...list, { name: 'SUM', text: 'x' }], /повторяется/],
])('problem: %s', (_name, snippets, want) => {
  expect(problem(snippets)).toEqual(
    typeof want === 'string' ? want : (expect.stringMatching(want) as string),
  );
});
