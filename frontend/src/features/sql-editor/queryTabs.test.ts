import { describe, expect, test } from 'vitest';

import {
  addTab,
  closeTab,
  moveTab,
  nextTitle,
  type QueryTabs,
  renameTab,
  selectTab,
  setTabText,
  stepTab,
} from './queryTabs';

const tab = (id: string, title = id) => ({ id, title, text: '' });
const doc = (active: string, ...ids: string[]): QueryTabs => ({
  tabs: ids.map((id) => tab(id)),
  activeTab: active,
});
const ids = (d: QueryTabs) => d.tabs.map((t) => t.id).join('');

test.each([
  [[], 'Запрос 1'],
  [['Запрос 1', 'Запрос 7', 'отчёт'], 'Запрос 8'],
  [['Запрос 3 копия'], 'Запрос 1'],
])('nextTitle after %j', (titles, want) => {
  expect(nextTitle(titles.map((t) => tab(t)))).toBe(want);
});

test('addTab opens the new tab and leaves the old state alone', () => {
  const d = doc('a', 'a');
  const got = addTab(d);
  expect(got.tabs).toHaveLength(2);
  expect(got.activeTab).toBe(got.tabs[1]?.id);
  expect(ids(d)).toBe('a');
});

describe('closeTab', () => {
  test.each([
    ['the right neighbour opens', 'b', 'b', 'ac', 'c'],
    ['the last one: the left neighbour', 'c', 'c', 'ab', 'b'],
    ['another tab: the active one stays', 'a', 'c', 'ab', 'a'],
    ['no such tab', 'a', 'x', 'abc', 'a'],
  ])('%s', (_, active, id, tabs, want) => {
    const got = closeTab(doc(active, 'a', 'b', 'c'), id);
    expect([ids(got), got.activeTab]).toEqual([tabs, want]);
  });

  test('the only tab stays', () => {
    expect(ids(closeTab(doc('a', 'a'), 'a'))).toBe('a');
  });
});

test.each([
  ['a', 1, 'b'],
  ['c', 1, 'a'],
  ['a', -1, 'c'],
])('stepTab from %s by %i', (active, delta, want) => {
  expect(stepTab(doc(active, 'a', 'b', 'c'), delta).activeTab).toBe(want);
});

test.each([
  ['a', 'c', 'bca'],
  ['c', 'a', 'cab'],
  ['a', 'a', 'abc'],
  ['a', 'x', 'abc'],
])('moveTab %s to %s', (id, to, want) => {
  expect(ids(moveTab(doc('a', 'a', 'b', 'c'), id, to))).toBe(want);
});

test('selectTab ignores an unknown tab', () => {
  expect(selectTab(doc('a', 'a', 'b'), 'b').activeTab).toBe('b');
  expect(selectTab(doc('a', 'a', 'b'), 'x').activeTab).toBe('a');
});

test('renameTab trims, and keeps the title for an empty one', () => {
  expect(renameTab(doc('a', 'a'), 'a', ' отчёт ').tabs[0]?.title).toBe('отчёт');
  expect(renameTab(doc('a', 'a'), 'a', '  ').tabs[0]?.title).toBe('a');
});

test('setTabText changes one tab', () => {
  const got = setTabText(doc('a', 'a', 'b'), 'b', 'select 1');
  expect(got.tabs.map((t) => t.text)).toEqual(['', 'select 1']);
});
