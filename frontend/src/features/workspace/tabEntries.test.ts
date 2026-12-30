import { expect, test } from 'vitest';

import { best } from '../palette/rank';
import { seen, tabEntries, tabKey } from './tabEntries';
import type { Doc } from './useDocs';

const editor: Doc = {
  id: 'e',
  type: 'sql',
  title: 'SQL',
  tabs: [
    { id: '1', title: 'Запрос 1', text: '\n  select 1\nfrom goods' },
    { id: '2', title: 'Запрос 2', text: ' ' },
  ],
  activeTab: '2',
};
const table: Doc = { id: 't', type: 'object', kind: 'table', name: 'STOCK' };
const search: Doc = { id: 's', type: 'search' };
const docs = [editor, table, search];
const keys = (recent: string[]) => tabEntries(docs, recent, () => undefined).map((e) => e.key);

test.each([
  ['none shown yet', [], ['e/1', 'e/2', 't', 's']],
  ['the last shown first', ['s', 'e/2'], ['s', 'e/2', 'e/1', 't']],
  ['closed ones are skipped', ['gone', 't'], ['t', 'e/1', 'e/2', 's']],
])('order: %s', (_name, recent, want) => {
  expect(keys(recent)).toEqual(want);
});

test('a query tells its first line, an object its kind', () => {
  const got = tabEntries(docs, [], () => undefined);
  expect(got.map((e) => [e.label, e.detail])).toEqual([
    ['Запрос 1', 'select 1'],
    ['Запрос 2', 'пустой запрос'],
    ['STOCK', 'таблица'],
    ['Поиск', ''],
  ]);
  expect(got[2]?.object).toBe('table:STOCK');
});

test('a query is found by its text, after what is found by name', () => {
  const goods: Doc = { ...table, id: 'g', name: 'GOODS' };
  const got = best(
    tabEntries([...docs, goods], [], () => undefined),
    'goods',
    10,
  );
  expect(got.map((e) => e.key)).toEqual(['g', 'e/1']);
});

test('seen moves a tab to the front', () => {
  expect(seen(['a', 'b', 'c'], 'c')).toEqual(['c', 'a', 'b']);
  const same = ['a', 'b'];
  expect(seen(same, 'a')).toBe(same);
  expect(tabKey(editor)).toBe('e/2');
});
