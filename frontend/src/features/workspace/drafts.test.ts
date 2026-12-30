import { expect, test } from 'vitest';

import { routineTarget } from '../debugger/target';
import { config } from '../../wailsjs/go/models';
import { fromDraft, maxScriptDraft, restore, toDrafts } from './drafts';
import type { Doc, ScriptDoc } from './useDocs';

const script = (o: Partial<ScriptDoc>): ScriptDoc => ({
  id: 's',
  type: 'script',
  title: 's.sql',
  path: '/s.sql',
  encoding: 'UTF-8',
  text: 'a',
  saved: 'a',
  ...o,
});
const table: Doc = { id: 'o', type: 'object', kind: 'table', name: 'T' };

test('tabs come back in their order, with the open one', () => {
  const docs: Doc[] = [
    table,
    {
      id: 'q',
      type: 'sql',
      title: 'SQL',
      tabs: [
        { id: '1', title: 'Запрос 1', text: 'select 1' },
        { id: '2', title: 'Запрос 2', text: '' },
      ],
      activeTab: '2',
    },
    { id: 'm', type: 'monitor' },
    { id: 'n', type: 'object', kind: 'table', name: '' }, // new: nothing to open
    { id: 'i', type: 'import', table: 'T' },
    { id: 'd', type: 'debug', target: routineTarget('procedure', 'P') },
  ];
  const got = restore(toDrafts(docs, 'm'), []);
  expect(got.docs.map((d) => d.type)).toEqual(['object', 'sql', 'monitor']);
  expect(got.activeId).toBe(got.docs[2]?.id);
  expect(got.docs[0]).toMatchObject({ kind: 'table', name: 'T' });
  const sql = got.docs[1];
  if (sql?.type !== 'sql') throw new Error('not an editor');
  expect(sql.tabs.map((t) => t.text)).toEqual(['select 1', '']);
  expect(sql.activeTab).toBe(sql.tabs[1]?.id);
});

test.each([
  ['without edits only the path', script({}), { edited: false, text: '' }],
  ['with edits the text', script({ text: 'b' }), { edited: true, text: 'b' }],
  ['new with a text', script({ path: '', text: 'b', saved: '' }), { edited: true, text: 'b' }],
  ['emptied', script({ text: '' }), { edited: true, text: '' }],
  ['new and empty', script({ path: '', text: '', saved: '' }), undefined],
  [
    'too long for a draft',
    script({ text: 'x'.repeat(maxScriptDraft + 1) }),
    { edited: false, text: '' },
  ],
])('script %s', (_name, doc, want) => {
  const got = toDrafts([doc])[0]?.script;
  if (want) expect(got).toMatchObject(want);
  else expect(got).toBeUndefined();
});

test('a script with edits is unsaved after a restart', () => {
  const d = config.Draft.createFrom({
    type: 'script',
    title: 's.sql',
    script: { path: '/s.sql', encoding: 'UTF-8', edited: true, text: 'b', saved: 'a' },
  });
  expect(fromDraft(d)).toMatchObject({ text: 'b', saved: 'a' });
});

test('drafts saved before the other types are editors, unknown types are skipped', () => {
  const old = config.Draft.createFrom({ id: '1', title: 'SQL', tabs: [{ title: '', text: 'x' }] });
  const got = restore([config.Draft.createFrom({ type: 'later' }), old], []);
  expect(got.docs).toHaveLength(1);
  expect(got.docs[0]).toMatchObject({ type: 'sql', tabs: [{ title: 'Запрос 1', text: 'x' }] });
  expect(got.activeId).toBe(got.docs[0]?.id);
});

test('a tab opened before the drafts came is kept and not doubled', () => {
  const saved = toDrafts([
    { id: 'x', type: 'search' },
    { ...table, id: 'y' },
  ]);
  const got = restore(saved, [table]);
  expect(got.docs.map((d) => d.type)).toEqual(['search', 'object']);
  expect(got.docs[1]?.id).toBe('o');
});

test('edits made before the drafts came are kept next to the saved ones', () => {
  const edited = (text: string): Doc => ({ ...table, edit: { stamp: 's', parts: [text] } });
  const texts = (docs: Doc[]) => docs.map((d) => d.type === 'object' && d.edit?.parts[0]);
  const saved = toDrafts([edited('A')]);
  expect(texts(restore(saved, [edited('B')]).docs)).toEqual(['A', 'B']);
  expect(texts(restore(saved, [edited('A')]).docs)).toEqual(['A']);
  expect(texts(restore(saved, [table]).docs)).toEqual(['A']);
});
