import { expect, test } from 'vitest';

import { type Closed, remember, reopen } from './closedTabs';
import type { Doc, SqlDoc } from './useDocs';

const editor = (id: string, ...texts: string[]): SqlDoc => ({
  id,
  type: 'sql',
  title: 'SQL',
  tabs: texts.map((text, i) => ({
    id: `${id}${String(i)}`,
    title: `Запрос ${String(i + 1)}`,
    text,
  })),
  activeTab: `${id}0`,
});
const table: Doc = { id: 't', type: 'object', kind: 'table', name: 'T' };
const doc = (d: Doc): Closed => ({ type: 'doc', at: 0, doc: d });
const query = (docId: string, text: string): Closed => ({
  type: 'query',
  at: 1,
  docId,
  title: 'SQL',
  tab: { id: 'x', title: 'Запрос 2', text },
});

test.each<[string, Closed, number]>([
  ['an editor with a text', doc(editor('a', '', 'select 1')), 1],
  ['an empty editor', doc(editor('a', ' ')), 0],
  ['a query', query('a', 'select 1'), 1],
  ['an empty query', query('a', ''), 0],
  ['an object', doc(table), 1],
  ['a new object without edits', doc({ ...table, name: '' }), 0],
  ['an import', doc({ id: 'i', type: 'import', table: 'T' }), 0],
])('%s is remembered or not', (_name, c, want) => {
  expect(remember([], c)).toHaveLength(want);
});

test('a query goes back to its place in its editor', () => {
  const got = reopen([table, editor('a', '1', '3')], query('a', '2'));
  const back = got.docs[1] as SqlDoc;
  expect(back.tabs.map((t) => t.text)).toEqual(['1', '2', '3']);
  expect(back.tabs.find((t) => t.id === back.activeTab)?.text).toBe('2');
  expect(got.activeId).toBe('a');
});

test('a query of a closed editor gets an editor of its own', () => {
  const got = reopen([table], query('a', '2'));
  expect(got.docs).toHaveLength(2);
  expect(got.docs[1]).toMatchObject({ type: 'sql', tabs: [{ text: '2' }] });
});

test('a tab comes back under a new ID, one that is open is shown', () => {
  const got = reopen([table], doc(editor('a', '1')));
  expect(got.docs.map((d) => d.type)).toEqual(['sql', 'object']);
  expect(got.docs[0]?.id).not.toBe('a');
  const other: Doc = { id: 'm', type: 'monitor' };
  expect(reopen([other, table], doc({ ...table, id: 'old' }))).toEqual({
    docs: [other, table],
    activeId: 't',
  });
});

test('a closed tab with edits comes back next to an open one without them', () => {
  const edited: Doc = { ...table, id: 'old', edit: { stamp: 's', parts: ['A'] } };
  const got = reopen([table], doc(edited));
  expect(got.docs).toHaveLength(2);
  expect(got.docs.find((d) => d.id === got.activeId)).toMatchObject({ edit: { parts: ['A'] } });
  expect(reopen([{ ...edited, id: 'o' }], doc(edited)).docs).toHaveLength(1);
});
