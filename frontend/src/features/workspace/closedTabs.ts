import { newTabId, type QueryTab } from '../sql-editor/queryTabs';
import { covers, nextId } from './drafts';
import type { Doc, SqlDoc } from './useDocs';

// Closed is a tab that can be opened again: one of the workspace or a query
// tab of an editor. at is its place.
export type Closed =
  | { type: 'doc'; at: number; doc: Doc }
  | { type: 'query'; at: number; docId: string; title: string; tab: QueryTab };

const maxClosed = 30;

// remember adds a closed tab to the list, the last one first. One without a
// text, or that runs something of its own, is not worth it.
export function remember(list: Closed[], c: Closed): Closed[] {
  return isWorth(c) ? [c, ...list].slice(0, maxClosed) : list;
}

function isWorth(c: Closed): boolean {
  if (c.type === 'query') return c.tab.text.trim() !== '';
  switch (c.doc.type) {
    case 'sql':
      return c.doc.tabs.some((t) => t.text.trim() !== '');
    case 'script':
      return c.doc.path !== '' || c.doc.text.trim() !== '';
    case 'object':
      return c.doc.name !== '' || c.doc.edit !== undefined;
    case 'import':
    case 'debug':
      return false;
    default:
      return true;
  }
}

// reopen puts a closed tab back in its place, under a new ID: the old one
// named a transaction. An object open meanwhile is shown instead, unless the
// closed tab has edits that are not in it. A query tab whose editor is gone
// gets one of its own.
export function reopen(docs: Doc[], c: Closed): { docs: Doc[]; activeId: string } {
  if (c.type === 'query') {
    const tab = { ...c.tab, id: newTabId() };
    const editor = docs.find((d): d is SqlDoc => d.id === c.docId && d.type === 'sql');
    if (editor) {
      const next = { ...editor, tabs: insert(editor.tabs, c.at, tab), activeTab: tab.id };
      return { docs: docs.map((d) => (d.id === editor.id ? next : d)), activeId: editor.id };
    }
    const doc: Doc = { id: nextId(), type: 'sql', title: c.title, tabs: [tab], activeTab: tab.id };
    return { docs: [...docs, doc], activeId: doc.id };
  }
  const open = docs.find((d) => covers(d, c.doc));
  if (open) return { docs, activeId: open.id };
  const doc: Doc =
    c.doc.type === 'sql'
      ? { ...c.doc, id: nextId(), autorun: false }
      : c.doc.type === 'object'
        ? { ...c.doc, id: nextId(), goto: undefined }
        : { ...c.doc, id: nextId() };
  return { docs: insert(docs, c.at, doc), activeId: doc.id };
}

const insert = <T>(list: T[], at: number, x: T): T[] => [
  ...list.slice(0, at),
  x,
  ...list.slice(at),
];
