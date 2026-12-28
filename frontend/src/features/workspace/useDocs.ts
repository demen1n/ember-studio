import { useCallback, useEffect, useRef, useState } from 'react';

import { Drafts, SaveDrafts } from '../../wailsjs/go/api/App';
import type { config } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { scriptRuns } from '../script-runner/scriptRuns';
import { newTab, type QueryTab, type QueryTabs } from '../sql-editor/queryTabs';
import { step } from './tabStrip';
import { type Closed, remember, reopen } from './closedTabs';
import { blockTarget, type DebugTarget, sameTarget, targetName } from '../debugger/target';
import { join, nextId } from './drafts';
import { DraftSaver } from './draftSaver';
import { type Share, SharedTabs, type Shown } from './sharedTabs';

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
// edit is the source of a routine edited and not compiled yet.
export type ObjectDoc = {
  id: string;
  type: 'object';
  kind: string;
  name: string;
  goto?: Goto;
  edit?: RoutineEdit;
};
// RoutineEdit is an edited source; form is the header of a trigger as JSON.
export interface RoutineEdit {
  stamp: string; // of the version it was edited from
  parts: string[];
  form?: string;
}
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
// ImportDoc is the wizard that loads a file into a table; it asks for the
// table when there is none yet.
export type ImportDoc = { id: string; type: 'import'; table: string };
// DebugDoc steps through a routine or an EXECUTE BLOCK, one tab for each.
export type DebugDoc = { id: string; type: 'debug'; target: DebugTarget };
// SingleDoc is a tool with one tab per connection: the metadata search, the
// comparison with another database, the monitoring.
export type SingleDoc = { id: string; type: 'search' | 'compare' | 'monitor' | 'validity' };
export type Doc = SqlDoc | ObjectDoc | ScriptDoc | ImportDoc | DebugDoc | SingleDoc;

function sqlDoc(title: string, text: string, autorun = false): SqlDoc {
  const tab = newTab([], text);
  return { id: nextId(), type: 'sql', title, tabs: [tab], activeTab: tab.id, autorun };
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
  validity: 'Недействительные объекты',
};

export function docTitle(d: Doc): string {
  if (d.type === 'sql' || d.type === 'script') return d.title;
  if (d.type === 'import') return d.table || 'Импорт';
  if (d.type === 'debug') return `Отладка: ${targetName(d.target)}`;
  if (d.type !== 'object') return singleTitles[d.type];
  return d.name || (newTitles[d.kind] ?? 'новый объект');
}

export const draftSaver = new DraftSaver<config.Draft[]>(SaveDrafts, 800);

const sharedTabs = new SharedTabs({
  // The last changes of a connection just closed may still wait.
  read: (profileId) => draftSaver.flush().then(() => Drafts(profileId)),
  save: (profileId, drafts) => {
    draftSaver.schedule(profileId, drafts);
  },
});

// useDocs keeps the tabs of one connection: SQL editors and object cards.
// They survive a restart together with those of the other connections of the
// profile; see SharedTabs.
export function useDocs(profileId: string) {
  const [docs, setDocs] = useState<Doc[]>([]);
  const [activeId, setActiveId] = useState<string>();
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState(''); // the tabs are not read or not saved

  const opened = useRef(docs); // while the drafts load
  useEffect(() => {
    opened.current = docs;
  }, [docs]);
  const share = useRef<Share>(undefined);
  useEffect(() => {
    let closed = false;
    const mine = sharedTabs.open(profileId);
    share.current = mine;
    const show = (tabs: Shown) => {
      if (closed) return;
      const got = join(tabs, opened.current);
      const list = got.docs.length > 0 ? got.docs : [sqlDoc('SQL', '')];
      setDocs(list);
      setActiveId((id) => id ?? got.activeId ?? list[0]?.id);
      setLoaded(true);
    };
    mine.tabs.then(show, (e: unknown) => {
      if (!closed) setError(errorText(e));
      show({ docs: [] });
    });
    return () => {
      closed = true;
      mine.close();
    };
  }, [profileId]);

  useEffect(
    () =>
      draftSaver.subscribe((id, e) => {
        if (id === profileId && e !== undefined)
          setError(`Вкладки не сохранены на случай перезапуска: ${errorText(e)}`);
      }),
    [profileId],
  );
  const clearError = useCallback(() => {
    setError('');
  }, []);

  const active = docs.find((d) => d.id === activeId) ?? docs.at(-1);

  // Save the tabs a moment after the last change.
  const shownId = active?.id;
  useEffect(() => {
    if (!loaded) return;
    share.current?.update({ docs, activeId: shownId });
  }, [docs, shownId, loaded]);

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

  const openDebug = useCallback(
    (target: DebugTarget) => {
      const found = docs.find((d) => d.type === 'debug' && sameTarget(d.target, target));
      if (found) {
        setActiveId(found.id);
        return;
      }
      const doc: DebugDoc = { id: nextId(), type: 'debug', target };
      setDocs((list) => [...list, doc]);
      setActiveId(doc.id);
    },
    [docs],
  );

  const openDebugBlock = useCallback(
    (block: string) => {
      openDebug(blockTarget(block));
    },
    [openDebug],
  );

  // setImportTable gives an import tab its table; a tab that this table has
  // already is shown instead.
  const setImportTable = useCallback(
    (id: string, table: string) => {
      const found = docs.find((d) => d.type === 'import' && d.table === table);
      if (found) {
        setDocs((list) => list.filter((d) => d.id !== id));
        setActiveId(found.id);
        return;
      }
      setDocs((list) =>
        list.map((d) => (d.id === id && d.type === 'import' ? { ...d, table } : d)),
      );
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

  // editObject keeps the edits of a routine, for a restart too.
  const editObject = useCallback((id: string, edit: RoutineEdit | undefined) => {
    setDocs((list) =>
      list.map((d) => (d.id === id && d.type === 'object' && d.edit !== edit ? { ...d, edit } : d)),
    );
  }, []);

  const closed = useRef<Closed[]>([]);
  const close = useCallback((id: string) => {
    scriptRuns.forget(id);
    const at = opened.current.findIndex((d) => d.id === id);
    const doc = opened.current[at];
    if (doc) closed.current = remember(closed.current, { type: 'doc', at, doc });
    setDocs((list) => list.filter((d) => d.id !== id));
  }, []);
  const queryClosed = useCallback((d: SqlDoc, tab: QueryTab) => {
    const at = d.tabs.findIndex((t) => t.id === tab.id);
    const c: Closed = { type: 'query', at, docId: d.id, title: d.title, tab };
    closed.current = remember(closed.current, c);
  }, []);

  // stepTab shows the next (+1) or previous (-1) tab of the strip.
  const stepTab = useCallback((by: -1 | 1, from: string | undefined) => {
    const got = step(opened.current, from, by);
    setDocs(got.docs);
    setActiveId(got.activeId);
  }, []);

  // reopenClosed opens the tab closed last and returns its ID.
  const reopenClosed = useCallback(() => {
    const [last, ...rest] = closed.current;
    if (!last) return undefined;
    closed.current = rest;
    const got = reopen(opened.current, last);
    setDocs(got.docs);
    setActiveId(got.activeId);
    return got.activeId;
  }, []);

  return {
    docs,
    loaded,
    error,
    clearError,
    active,
    setActiveId,
    openObject,
    openSql,
    openImport,
    openDebug,
    openDebugBlock,
    setImportTable,
    openSearch,
    openTool: openSingle,
    patchSql,
    renameObject,
    editObject,
    queryClosed,
    reopenClosed,
    stepTab,
    openScript,
    patchScript,
    close,
  };
}
