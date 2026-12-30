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

const proc = (id: string, text?: string): Doc => ({
  id,
  type: 'object',
  kind: 'procedure',
  name: 'P',
  ...(text !== undefined && { edit: { stamp: 's', parts: [text] } }),
});
const edits = (drafts: config.Draft[]) => drafts.map((d) => d.routine?.parts[0]);

test.each([
  ['different edits are both saved', 'A', 'B', ['A', 'B']],
  ['equal edits are saved once', 'A', 'A', ['A']],
  ['the edited one is saved, not the clean one', undefined, 'B', ['B']],
  ['the edited one is saved, not the clean one after it', 'A', undefined, ['A']],
  ['clean ones are saved once', undefined, undefined, [undefined]],
])('one procedure in two connections: %s', async (_name, one, two, want) => {
  file = [];
  const tabs = new SharedTabs({ read, save });
  const a = tabs.open('p');
  const b = tabs.open('p');
  await a.tabs;
  await b.tabs;
  const inA = { docs: [proc('a', one)], activeId: 'a' };
  const inB = { docs: [proc('b', two)], activeId: 'b' };
  // Whichever is shown last.
  a.update(inA);
  b.update(inB);
  expect(edits(file)).toEqual(want);
  a.update(inA);
  expect(edits(file)).toEqual(want);
});

test.each([
  ['the first', 0],
  ['the second', 1],
])('different edits outlive a disconnect of %s and a restart', async (_name, closed) => {
  file = [];
  const tabs = new SharedTabs({ read, save });
  const shares = [tabs.open('p'), tabs.open('p')];
  await Promise.all(shares.map((s) => s.tabs));
  const shown = [
    { docs: [proc('a', 'A')], activeId: 'a' },
    { docs: [proc('b', 'B')], activeId: 'b' },
  ];
  shares.forEach((s, i) => {
    s.update(shown[i] ?? { docs: [] });
  });
  shares[closed]?.close();
  shares[1 - closed]?.update(shown[1 - closed] ?? { docs: [] });
  expect(edits(file).sort()).toEqual(['A', 'B']);

  const restarted = await new SharedTabs({ read, save }).open('p').tabs;
  expect(edits(toDrafts(restarted.docs)).sort()).toEqual(['A', 'B']);
});

test('tabs that did not get to the file come back to the next connection', async () => {
  const lost = vi.fn<() => Promise<config.Draft[] | undefined>>(read);
  const tabs = new SharedTabs({ read: lost, save: () => undefined });
  const a = tabs.open('p');
  await a.tabs;
  a.update({ docs: [sql('a', 'typed')], activeId: 'a' });
  a.close();
  lost.mockResolvedValue(undefined);
  tabs.open('p').close(); // before it is read
  expect(labels((await tabs.open('p').tabs).docs)).toEqual(['typed']);
});
