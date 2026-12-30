import { kindNames } from '../palette/entries';
import type { Entry } from '../palette/rank';
import { docIcon } from './docIcon';
import { type Doc, docTitle } from './useDocs';

// TabEntry is an open tab in a list: every query of an SQL editor has its own.
export interface TabEntry extends Entry {
  doc: Doc;
  object?: string; // the key of its object among those of the database
}

// tabKey tells a tab of the strip; of an editor, the query that is shown.
export const tabKey = (d: Doc) => (d.type === 'sql' ? queryKey(d.id, d.activeTab) : d.id);
const queryKey = (docId: string, tabId: string) => `${docId}/${tabId}`;

const maxRecent = 200;

// seen puts a tab that is shown before those shown earlier.
export const seen = (recent: string[], key: string) =>
  recent[0] === key ? recent : [key, ...recent.filter((k) => k !== key)].slice(0, maxRecent);

// tabEntries lists the open tabs, those shown last first and then those not
// shown yet, as they stand in the strip.
export function tabEntries(
  docs: Doc[],
  recent: string[],
  show: (docId: string, queryId?: string) => void,
): TabEntry[] {
  const place = new Map(recent.map((k, i) => [k, i]));
  const at = (e: TabEntry) => place.get(e.key) ?? recent.length;
  return docs.flatMap((d) => entriesOf(d, show)).sort((a, b) => at(a) - at(b));
}

function entriesOf(d: Doc, show: (docId: string, queryId?: string) => void): TabEntry[] {
  const base = { doc: d, glyph: docIcon(d), open: true };
  if (d.type === 'sql') {
    return d.tabs.map((t) => ({
      ...base,
      key: queryKey(d.id, t.id),
      label: t.title,
      detail: firstLine(t.text) || 'пустой запрос',
      text: t.text,
      run: () => {
        show(d.id, t.id);
      },
    }));
  }
  const entry: TabEntry = {
    ...base,
    key: d.id,
    label: docTitle(d),
    detail: d.type === 'object' ? (kindNames[d.kind] ?? '') : d.type === 'script' ? d.path : '',
    run: () => {
      show(d.id);
    },
  };
  if (d.type === 'object' && d.name !== '') entry.object = `${d.kind}:${d.name}`;
  return [entry];
}

const maxLine = 200;

const firstLine = (text: string) => text.trimStart().slice(0, maxLine).split('\n', 1)[0] ?? '';
