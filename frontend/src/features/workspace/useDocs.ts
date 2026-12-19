import { useCallback, useEffect, useRef, useState } from 'react';

import { Drafts, SaveDrafts } from '../../wailsjs/go/api/App';
import { config } from '../../wailsjs/go/models';
import { scriptRuns } from '../script-runner/scriptRuns';
import { newTab, newTabId, type QueryTabs } from '../sql-editor/queryTabs';

// ScriptFile is the part of api.ScriptFile a script tab starts from.
interface ScriptFile {
  name: string;
  path: string;
  encoding: string;
  text: string;
}

// SqlDoc is an SQL editor: query tabs in one transaction. autorun runs the
// open tab once it is ready.
export type SqlDoc = QueryTabs & { id: string; type: 'sql'; title: string; autorun?: boolean };
// Goto is a place in the source of a routine to show: a search hit. Line
// counts from the start of the stored source, which ends the editor part
// and has lines lines. seq changes to show the same place again.
export interface Goto {
  part: number;
  line: number;
  column: number;
  length: number;
  lines: number;
  seq: number;
}
export type ObjectDoc = { id: string; type: 'object'; kind: string; name: string; goto?: Goto };
// ScriptDoc is a script file; saved is the text as it is on disk.
export type ScriptDoc = {
  id: string;
  type: 'script';
  title: string;
  path: string;
  encoding: string;
  text: string;
  saved: string;
};
// ImportDoc is the wizard that loads a file into a table.
export type ImportDoc = { id: string; type: 'import'; table: string };
// SingleDoc is a tool with one tab per connection: the metadata search, the
// comparison with another database, the monitoring.
export type SingleDoc = { id: string; type: 'search' | 'compare' | 'monitor' };
export type Doc = SqlDoc | ObjectDoc | ScriptDoc | ImportDoc | SingleDoc;

// Doc IDs also name the tab transaction on the Go side: unique per session.
const nextId = () => `d${crypto.randomUUID().slice(0, 8)}`;

function sqlDoc(title: string, text: string, autorun = false): SqlDoc {
  const tab = newTab([], text);
  return { id: nextId(), type: 'sql', title, tabs: [tab], activeTab: tab.id, autorun };
}

// fromDraft restores a saved editor; untitled tabs are numbered.
function fromDraft(d: config.Draft): SqlDoc {
  const tabs = d.tabs.map((t, i) => ({
    id: newTabId(),
    title: t.title || `Запрос ${String(i + 1)}`,
    text: t.text,
  }));
  const first = tabs[0] ?? newTab([]);
  if (tabs.length === 0) tabs.push(first);
  const activeTab = (tabs[d.active] ?? first).id;
  return { id: nextId(), type: 'sql', title: d.title, tabs, activeTab };
}

function toDraft(d: SqlDoc): config.Draft {
  return config.Draft.createFrom({
    id: d.id,
    title: d.title,
    tabs: d.tabs.map((t) => ({ title: t.title, text: t.text })),
    active: Math.max(
      0,
      d.tabs.findIndex((t) => t.id === d.activeTab),
    ),
  });
}

const newTitles: Record<string, string> = {
  procedure: 'новая процедура',
  function: 'новая функция',
  package: 'новый пакет',
  trigger: 'новый триггер',
  table: 'новая таблица',
};

const singleTitles: Record<SingleDoc['type'], string> = {
  search: 'Поиск',
  compare: 'Сравнение',
  monitor: 'Мониторинг',
};

export function docTitle(d: Doc): string {
  if (d.type === 'sql' || d.type === 'script') return d.title;
  if (d.type === 'import') return d.table;
  if (d.type !== 'object') return singleTitles[d.type];
  return d.name || (newTitles[d.kind] ?? 'новый объект');
}

const saveDelay = 800;

// useDocs keeps the tabs of one connection: SQL editors and object cards.
// SQL tabs of the profile survive a restart.
export function useDocs(profileId: string) {
  const [docs, setDocs] = useState<Doc[]>([]);
  const [activeId, setActiveId] = useState<string>();
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    const restore = (saved: config.Draft[]) => {
      const list: Doc[] = saved.map(fromDraft);
      const first = list[0] ?? sqlDoc('SQL', '');
      setDocs(list.length > 0 ? list : [first]);
      setActiveId(first.id);
      setLoaded(true);
    };
    Drafts(profileId).then(restore, () => {
      restore([]);
    });
  }, [profileId]);

  // Save SQL tabs a moment after the last change.
  const timer = useRef<number>(undefined);
  useEffect(() => {
    if (!loaded) {
      return;
    }
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => {
      const drafts = docs.filter((d) => d.type === 'sql').map(toDraft);
      SaveDrafts(profileId, drafts).catch(() => undefined);
    }, saveDelay);
  }, [docs, loaded, profileId]);

  const openObject = useCallback(
    (kind: string, name: string, goto?: Goto) => {
      // An empty name is a new object: always a tab of its own.
      const found =
        name !== '' && docs.find((d) => d.type === 'object' && d.kind === kind && d.name === name);
      if (found) {
        if (goto) {
          setDocs((list) => list.map((d) => (d.id === found.id ? { ...d, goto } : d)));
        }
        setActiveId(found.id);
        return;
      }
      const doc: Doc = { id: nextId(), type: 'object', kind, name, goto };
      setDocs((list) => [...list, doc]);
      setActiveId(doc.id);
    },
    [docs],
  );

  // openImport opens the import wizard of a table, one tab per table.
  const openImport = useCallback(
    (table: string) => {
      const found = docs.find((d) => d.type === 'import' && d.table === table);
      if (found) {
        setActiveId(found.id);
        return;
      }
      const doc: ImportDoc = { id: nextId(), type: 'import', table };
      setDocs((list) => [...list, doc]);
      setActiveId(doc.id);
    },
    [docs],
  );

  // openSingle opens a tab that is one per connection.
  const openSingle = useCallback(
    (type: SingleDoc['type']) => {
      const found = docs.find((d) => d.type === type);
      if (found) {
        setActiveId(found.id);
        return;
      }
      const doc: SingleDoc = { id: nextId(), type };
      setDocs((list) => [...list, doc]);
      setActiveId(doc.id);
    },
    [docs],
  );
  const openSearch = useCallback(() => {
    openSingle('search');
  }, [openSingle]);
  const openCompare = useCallback(() => {
    openSingle('compare');
  }, [openSingle]);
  const openMonitor = useCallback(() => {
    openSingle('monitor');
  }, [openSingle]);

  const openSql = useCallback((title: string, text: string, autorun = false) => {
    const doc = sqlDoc(title, text, autorun);
    setDocs((list) => [...list, doc]);
    setActiveId(doc.id);
  }, []);

  // openScript opens a script file in a tab, or a new empty script.
  const openScript = useCallback((f?: ScriptFile) => {
    const doc: ScriptDoc = {
      id: nextId(),
      type: 'script',
      title: f?.name ?? 'скрипт',
      path: f?.path ?? '',
      encoding: f?.encoding ?? 'UTF-8',
      text: f?.text ?? '',
      saved: f?.path ? f.text : '', // a new script with text is not saved yet
    };
    setDocs((list) => [...list, doc]);
    setActiveId(doc.id);
  }, []);

  const patchScript = useCallback((id: string, patch: Partial<ScriptDoc>) => {
    setDocs((list) =>
      list.map((d) => (d.id === id && d.type === 'script' ? { ...d, ...patch } : d)),
    );
  }, []);

  // patchSql changes an SQL editor: its tabs, texts, autorun.
  const patchSql = useCallback((id: string, patch: (d: SqlDoc) => SqlDoc) => {
    setDocs((list) => list.map((d) => (d.id === id && d.type === 'sql' ? patch(d) : d)));
  }, []);

  // renameObject follows an object tab to the name it was compiled under.
  const renameObject = useCallback((id: string, name: string) => {
    setDocs((list) => list.map((d) => (d.id === id && d.type === 'object' ? { ...d, name } : d)));
  }, []);

  const close = useCallback((id: string) => {
    scriptRuns.forget(id);
    setDocs((list) => list.filter((d) => d.id !== id));
  }, []);

  const active = docs.find((d) => d.id === activeId) ?? docs.at(-1);

  return {
    docs,
    loaded,
    active,
    setActiveId,
    openObject,
    openSql,
    openImport,
    openSearch,
    openCompare,
    openMonitor,
    patchSql,
    renameObject,
    openScript,
    patchScript,
    close,
  };
}
