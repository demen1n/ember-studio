import { config } from '../../wailsjs/go/models';
import { newTab, newTabId } from '../sql-editor/queryTabs';
import type { Doc, SingleDoc, SqlDoc } from './useDocs';

// Doc IDs also name the tab transaction on the Go side: unique per session.
export const nextId = () => `d${crypto.randomUUID().slice(0, 8)}`;

// An edited script longer than this is not kept in the drafts: it would be
// written anew after every pause in typing. Closing asks about it anyway.
export const maxScriptDraft = 5_000_000;

// toDrafts lists the tabs to open again after a restart. A new object has no
// name to open it by, an import would start from nothing: both are left out.
export function toDrafts(docs: Doc[], activeId?: string): config.Draft[] {
  return docs.flatMap((d) => {
    const fields = draftFields(d);
    return fields
      ? [
          config.Draft.createFrom({
            id: d.id,
            title: '',
            active: 0,
            open: d.id === activeId,
            ...fields,
          }),
        ]
      : [];
  });
}

function draftFields(d: Doc): Partial<config.Draft> | undefined {
  switch (d.type) {
    case 'sql':
      return {
        title: d.title,
        tabs: d.tabs.map((t) => config.DraftTab.createFrom({ title: t.title, text: t.text })),
        active: Math.max(
          0,
          d.tabs.findIndex((t) => t.id === d.activeTab),
        ),
      };
    case 'object':
      return d.name === '' ? undefined : { type: 'object', kind: d.kind, name: d.name };
    case 'script': {
      const edited = d.text !== d.saved && d.text.length <= maxScriptDraft;
      if (!edited && d.path === '') return undefined;
      const text = edited ? d.text : '';
      return {
        type: 'script',
        title: d.title,
        script: config.ScriptDraft.createFrom({
          path: d.path,
          encoding: d.encoding,
          edited,
          text,
        }),
      };
    }
    case 'import':
    case 'debug': // its session ends with the program
      return undefined;
    default:
      return { type: d.type };
  }
}

// fromDraft opens a saved tab; undefined for a type this version does not know.
export function fromDraft(d: config.Draft): Doc | undefined {
  const id = nextId();
  switch (d.type ?? '') {
    case '':
      return sqlFromDraft(id, d);
    case 'object':
      return d.kind && d.name ? { id, type: 'object', kind: d.kind, name: d.name } : undefined;
    case 'script':
      return d.script
        ? {
            id,
            type: 'script',
            title: d.title,
            path: d.script.path,
            encoding: d.script.encoding,
            text: d.script.text,
            saved: d.script.saved ?? '',
          }
        : undefined;
    case 'search':
    case 'compare':
    case 'monitor':
    case 'validity':
      return { id, type: d.type as SingleDoc['type'] };
    default:
      return undefined;
  }
}

// sqlFromDraft restores an editor; untitled query tabs are numbered.
function sqlFromDraft(id: string, d: config.Draft): SqlDoc {
  const tabs = (d.tabs ?? []).map((t, i) => ({
    id: newTabId(),
    title: t.title || `Запрос ${String(i + 1)}`,
    text: t.text,
  }));
  const first = tabs[0] ?? newTab([]);
  if (tabs.length === 0) tabs.push(first);
  const activeTab = (tabs[d.active] ?? first).id;
  return { id, type: 'sql', title: d.title, tabs, activeTab };
}

// restore opens the saved tabs before those opened meanwhile.
export function restore(saved: config.Draft[], open: Doc[]): { docs: Doc[]; activeId?: string } {
  const list: Doc[] = [];
  let activeId: string | undefined;
  for (const s of saved) {
    const d = fromDraft(s);
    if (!d) continue;
    list.push(d);
    if (s.open) activeId = d.id;
  }
  return join({ docs: list, activeId: activeId ?? list[0]?.id }, open);
}

// join puts tabs before those that are open already; none is opened twice.
export function join(
  before: { docs: Doc[]; activeId?: string },
  open: Doc[],
): { docs: Doc[]; activeId?: string } {
  const list = before.docs.filter((d) => !open.some((o) => sameTab(o, d)));
  const active = list.find((d) => d.id === before.activeId) ?? list[0];
  return { docs: [...list, ...open], activeId: active?.id };
}

// sameTab tells two tabs of one object or one tool.
export function sameTab(a: Doc, b: Doc): boolean {
  if (a.type === 'object' && b.type === 'object') return a.kind === b.kind && a.name === b.name;
  const many = ['object', 'sql', 'script', 'import'];
  return a.type === b.type && !many.includes(a.type);
}
