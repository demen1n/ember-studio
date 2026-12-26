import { beforeEach, expect, test, vi } from 'vitest';

import type { config } from '../../wailsjs/go/models';
import { toDrafts } from './drafts';
import { SharedTabs } from './sharedTabs';
import type { Doc } from './useDocs';

const sql = (id: string, text: string): Doc => ({
  id,
  type: 'sql',
  title: 'SQL',
  tabs: [{ id: `${id}-1`, title: 'Запрос 1', text }],
  activeTab: `${id}-1`,
});
const table = (id: string): Doc => ({ id, type: 'object', kind: 'table', name: 'T' });

const label = (d: Doc) => (d.type === 'sql' ? (d.tabs[0]?.text ?? '') : d.type);
const labels = (docs: Doc[]) => docs.map(label);

let file: config.Draft[];
const read = vi.fn(() => Promise.resolve(file));
const save = (_id: string, drafts: () => config.Draft[]) => {
  file = drafts();
};
const saved = () => file.map((d) => d.tabs?.[0]?.text ?? d.type);

beforeEach(() => {
  file = toDrafts([sql('a', 'one')]);
  read.mockClear();
});

test('a second connection starts empty and both are saved', async () => {
  const tabs = new SharedTabs({ read, save });
  const a = tabs.open('p');
  const first = await a.tabs;
  expect(labels(first.docs)).toEqual(['one']);
  const b = tabs.open('p');
  expect((await b.tabs).docs).toEqual([]);

  b.update({ docs: [sql('b', 'two')], activeId: 'b' });
  expect(saved()).toEqual(['one', 'two']);
  expect(file.map((d) => d.open)).toEqual([false, true]);
  a.update({ docs: [...first.docs, sql('c', 'three')], activeId: 'c' });
  expect(saved()).toEqual(['one', 'three', 'two']);
  expect(read).toHaveBeenCalledTimes(1);
});

test('an empty editor and a tab open twice are saved once', async () => {
  const tabs = new SharedTabs({ read, save });
  const a = tabs.open('p');
  const b = tabs.open('p');
  await a.tabs;
  await b.tabs;
  a.update({ docs: [sql('a', 'one'), table('t1')], activeId: 'a' });
  b.update({ docs: [sql('b', ''), table('t2')], activeId: 't2' });
  expect(saved()).toEqual(['one', 'object']);
  expect(file[1]?.open).toBe(true);
  a.update({ docs: [sql('a', '')], activeId: 'a' });
  b.update({ docs: [sql('b', '')], activeId: 'b' });
  expect(saved()).toEqual(['']);
});

test('tabs of a closed connection stay in the file and come back to the next one', async () => {
  const tabs = new SharedTabs({ read, save });
  const a = tabs.open('p');
  const b = tabs.open('p');
  const first = await a.tabs;
  await b.tabs;
  b.update({ docs: [sql('b', 'two'), sql('x', '')], activeId: 'b' });
  b.close();
  b.update({ docs: [], activeId: undefined }); // too late
  a.update(first);
  expect(saved()).toEqual(['one', 'two']);

  const again = await tabs.open('p').tabs;
  expect(labels(again.docs)).toEqual(['two']);
  expect(again.docs[0]?.id).not.toBe('b');
  expect(again.activeId).toBe(again.docs[0]?.id);
  a.update(first);
  expect(saved()).toEqual(['one', 'two']);
});

test('after the last connection the file is read again', async () => {
  const tabs = new SharedTabs({ read, save });
  const a = tabs.open('p');
  await a.tabs;
  a.close();
  file = toDrafts([sql('n', 'new')]);
  expect(labels((await tabs.open('p').tabs).docs)).toEqual(['new']);
});

test('nothing replaces the file before it is read; a connection closed meanwhile loses nothing', async () => {
  let answer: (d: config.Draft[]) => void = () => undefined;
  const slow = () => new Promise<config.Draft[]>((resolve) => (answer = resolve));
  const write = vi.fn(save);
  const tabs = new SharedTabs({ read: slow, save: write });
  const a = tabs.open('p');
  const b = tabs.open('p');
  a.close();
  b.update({ docs: [sql('b', 'two')], activeId: 'b' });
  expect(write).not.toHaveBeenCalled();
  answer(file);
  expect((await a.tabs).docs).toEqual([]);
  expect(labels((await b.tabs).docs)).toEqual(['one']);
});

test('a file that is not read is told to the connection, which works on', async () => {
  const tabs = new SharedTabs({ read: () => Promise.reject(new Error('disk')), save });
  const a = tabs.open('p');
  await expect(a.tabs).rejects.toThrow('disk');
  a.update({ docs: [sql('a', 'new')], activeId: 'a' });
  expect(saved()).toEqual(['new']);
});
