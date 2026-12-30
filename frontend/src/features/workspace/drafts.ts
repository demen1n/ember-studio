import { config } from '../../wailsjs/go/models';
import { newTab, newTabId } from '../sql-editor/queryTabs';
import type { Doc, SingleDoc, SqlDoc } from './useDocs';

// Doc IDs also name the tab transaction on the Go side: unique per session.
export const nextId = () => `d${crypto.randomUUID().slice(0, 8)}`;

// An edited script longer than this is not kept in the drafts: it would be
// written anew after every pause in typing. Closing asks about it anyway. The
// same goes for the source of a routine.
export const maxScriptDraft = 5_000_000;

// isEditKept tells whether the edits of a routine come back after a restart.
export const isEditKept = (d: Doc) =>
  d.type === 'object' &&
  d.edit !== undefined &&
  d.edit.parts.reduce((n, p) => n + p.length, 0) <= maxScriptDraft;

// toDrafts lists the tabs to open again after a restart. A new object without
// a text of its own and an import would start from nothing: they are left out.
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
      if (d.name === '' && !isEditKept(d)) return undefined;
      return {
        type: 'object',
        kind: d.kind,
        name: d.name,
        ...(isEditKept(d) && { routine: config.RoutineDraft.createFrom(d.edit) }),
      };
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
      return d.kind && (d.name || d.routine)
        ? { id, type: 'object', kind: d.kind, name: d.name ?? '', edit: d.routine }
        : undefined;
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

// join puts tabs before those that are open already; none is opened twice,
// unless both have edits of their own.
export function join(
  before: { docs: Doc[]; activeId?: string },
  open: Doc[],
): { docs: Doc[]; activeId?: string } {
  const list = before.docs.filter((d) => isEditKept(d) || !open.some((o) => sameTab(o, d)));
  const active = list.find((d) => d.id === before.activeId) ?? list[0];
  const rest = open.filter((o) => !list.some((d) => isCopy(o, d)));
  return { docs: [...list, ...rest], activeId: active?.id };
}

// isCopy tells two tabs of which one is enough. Two connections may edit one
// object in different ways: those tabs are not copies.
export const isCopy = (a: Doc, b: Doc) => covers(a, b) || covers(b, a);

// covers tells that nothing of tab b is lost when only tab a stays.
export const covers = (a: Doc, b: Doc) =>
  sameTab(a, b) && (editText(b) === undefined || editText(a) === editText(b));

const editText = (d: Doc) =>
  d.type === 'object' && d.edit ? JSON.stringify([d.edit.parts, d.edit.form ?? '']) : undefined;

// sameTab tells two tabs of one object or one tool, whatever their edits.
function sameTab(a: Doc, b: Doc): boolean {
  if (a.type === 'object' && b.type === 'object')
    return a.kind === b.kind && a.name === b.name && a.name !== ''; // new ones differ
  const many = ['object', 'sql', 'script', 'import'];
  return a.type === b.type && !many.includes(a.type);
}
