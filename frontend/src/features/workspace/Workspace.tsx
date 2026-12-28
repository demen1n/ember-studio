import { useCallback, useEffect, useState } from 'react';

import { OpenScriptFile } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { ErrorBoundary } from '../../shared/ErrorBoundary';
import { Lazy } from '../../shared/Lazy';
import { Splitter } from '../../shared/Splitter';
import { Visible } from '../../shared/visible';
import { useStoredFlag, useStoredSize } from '../../shared/useStoredSize';
import { ConnectionList } from '../connections/ConnectionList';
import type { ConnectionCommands, Tool } from '../connections/connectionMenu';
import { asEnv } from '../connections/env';
import { CompareView } from '../compare/CompareView';
import { ExplorerPanel } from '../explorer/ExplorerPanel';
import { DebuggerView } from '../debugger/DebuggerView';
import { ValidityView } from '../validity/ValidityView';
import { MonitorView } from '../monitoring/MonitorView';
import { ImportTarget } from '../import/ImportTarget';
import { ImportWizard } from '../import/ImportWizard';
import { ObjectView } from '../object-editor/ObjectView';
import { ScriptDocView } from '../script-runner/ScriptDocView';
import { SearchView } from '../search/SearchView';
import { Palette } from '../palette/Palette';
import { usePalette } from '../palette/usePalette';
import { SqlDocView } from '../sql-editor/SqlDocView';
import { commandEntries } from './commands';
import { DocTabs } from './DocTabs';
import { EmptyWorkspace } from './EmptyWorkspace';
import type { LostTab } from './tabState';
import { type Doc, docTitle, type Goto, useDocs } from './useDocs';
import { useDocClose } from './useDocClose';
import { ActionDialog } from '../object-actions/ActionDialog';
import { ObjectActions } from '../object-actions/context';
import { useActionHost } from '../object-actions/useActionHost';
import { CloseDialogs } from './CloseDialogs';
import { useExplorerActions } from './useExplorerActions';
import { useVisits } from './useVisits';

// OpenRequest asks a workspace to show something: an object found by a search
// in another one, a new script, a tool, a tab. seq tells requests apart.
export type OpenRequest = { connId: string; seq: number } & (
  | { type: 'object'; kind: string; name: string; goto?: Goto }
  | { type: 'script'; name: string; text: string }
  | { type: 'tool'; tool: Tool }
  | { type: 'tab'; docId: string }
);

interface WorkspaceProps {
  connection: api.Connection;
  connections: api.Connection[]; // all open ones
  openRequest?: OpenRequest;
  onOpenIn: (r: OpenRequest) => void;
  gen: number; // grows on every reconnect
  busyId?: string; // the connection being reopened
  hidden: boolean;
  uncommitted: (connId: string) => boolean;
  commands: ConnectionCommands;
  onSnippets: () => void;
  onSettings: () => void;
  onLogs: () => void;
  onTabState: (connId: string, lost: LostTab[]) => void;
}

// crashHint says what a tab keeps when its view starts again.
const crashHint: Partial<Record<Doc['type'], string>> = {
  sql: 'Текст запросов и транзакция редактора сохраняются, результаты придётся получить заново.',
  script:
    'Текст скрипта сохраняется. Если скрипт выполняется, вкладка снова покажет его ход и кнопку отмены.',
  import: 'Если шла загрузка, она остановлена, незафиксированная пачка отменена.',
  debug: 'Если отладка шла, она начнётся заново, её транзакция откачена.',
  object: 'Правки, которые не были применены, потеряны.',
};

export function Workspace(props: WorkspaceProps) {
  const { connection, connections, openRequest, gen, hidden } = props;
  const { onOpenIn, onTabState } = props;
  const env = asEnv(connection.env);
  const docs = useDocs(connection.profileId);
  const host = useActionHost(connection.id);
  const closing = useDocClose(connection.id, docs.docs, docs.close);
  const { actions, error, clearError } = useExplorerActions(connection.id, docs, host.ask);
  const active = docs.active;
  const [treeW, setTreeW] = useStoredSize('explorer', 280, 160, 800);
  const [treeOpen, setTreeOpen] = useStoredFlag('explorer', true);
  const asking = docs.docs.find((d) => d.id === closing.asking);
  const unclosed = docs.docs.find((d) => d.id === closing.failed);
  const [fileError, setFileError] = useState('');
  const [querySlot, setQuerySlot] = useState<HTMLElement | null>(null);
  const [focusSeq, setFocusSeq] = useState(0);

  // The parent asks before a disconnect loses changes in these tabs.
  const tabState: LostTab[] = docs.docs
    .map((d) => ({ docId: d.id, title: docTitle(d), losses: closing.losses(d) }))
    .filter((t) => t.losses.length > 0);
  const tabStateKey = JSON.stringify(tabState);
  useEffect(() => {
    onTabState(connection.id, JSON.parse(tabStateKey) as LostTab[]);
  }, [connection.id, tabStateKey, onTabState]);

  // A reconnect drops the transactions and cursors of the old connection:
  // the views start afresh from the tab list.
  const { reset } = closing;
  useEffect(() => {
    reset();
  }, [gen, reset]);

  // Requests of other workspaces and of the status bar.
  const { openObject, openSearch, openScript, setActiveId } = docs;
  useEffect(() => {
    if (openRequest?.connId !== connection.id) return;
    const r = openRequest;
    if (r.type === 'script') {
      openScript({ name: r.name, path: '', encoding: 'UTF-8', text: r.text });
    } else if (r.type === 'object') openObject(r.kind, r.name, r.goto);
    else if (r.type === 'tab') setActiveId(r.docId);
    else docs.openTool(r.tool);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- a request is handled once
  }, [openRequest]);

  // Ctrl+Shift+F opens the search of the visible workspace.
  useEffect(() => {
    if (hidden) return;
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.code === 'KeyF') {
        e.preventDefault();
        openSearch();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => {
      window.removeEventListener('keydown', onKey);
    };
  }, [hidden, openSearch]);

  const newSql = () => {
    docs.openSql('SQL', '');
  };
  const newScript = () => {
    docs.openScript();
  };
  const newImport = () => {
    docs.openImport('');
  };
  const openScriptFile = () => {
    OpenScriptFile().then(
      (f: api.ScriptFile | null) => {
        if (f) docs.openScript(f);
      },
      (e: unknown) => {
        setFileError(errorText(e));
      },
    );
  };

  const palette = usePalette(!hidden);
  const showTab = useCallback(
    (id: string) => {
      setActiveId(id);
      setFocusSeq((n) => n + 1);
    },
    [setActiveId],
  );
  const go = useVisits(!hidden, docs.docs, active, showTab, openObject);

  return (
    <ObjectActions.Provider value={host.ask}>
      <div className={`workspace env-${env}`} hidden={hidden}>
        {docs.error && (
          <div className="error-banner" onClick={docs.clearError} title="Скрыть">
            {docs.error}
          </div>
        )}
        {(error || fileError) && (
          <div
            className="error-banner"
            onClick={() => {
              clearError();
              setFileError('');
            }}
          >
            {error || fileError}
          </div>
        )}
        {/* The dialog that asks shows the error itself. */}
        {closing.error && !asking && unclosed && (
          <div className="error-banner" role="alert" onClick={closing.clearError} title="Скрыть">
            Вкладка «{docTitle(unclosed)}» не закрыта: {closing.error}
          </div>
        )}
        <div className="workspace-body">
          <div className="side-pane" style={{ width: treeW }} hidden={!treeOpen}>
            <ConnectionList
              connections={connections}
              activeId={connection.id}
              busyId={props.busyId}
              uncommitted={props.uncommitted}
              commands={props.commands}
            />
            <ErrorBoundary
              key={gen}
              where="explorer"
              title="Дерево объектов не может быть показано"
            >
              {() => (
                <ExplorerPanel
                  connId={connection.id}
                  profileId={connection.profileId}
                  actions={actions}
                />
              )}
            </ErrorBoundary>
          </div>
          <Splitter
            size={treeW}
            onResize={setTreeW}
            collapsed={!treeOpen}
            onToggle={() => {
              setTreeOpen(!treeOpen);
            }}
          />
          <div className="workspace-docs">
            <DocTabs
              docs={docs.docs}
              activeId={active?.id}
              prod={env === 'prod'}
              losses={closing.losses}
              onQuerySlot={setQuerySlot}
              onSelect={showTab}
              onClose={closing.request}
              onNewSql={newSql}
              onNewScript={newScript}
              onOpenScript={openScriptFile}
              onImport={newImport}
            />
            {docs.docs.map((d) => (
              <div key={`${d.id}:${String(gen)}`} className="doc-body" hidden={d.id !== active?.id}>
                {/* A restored tab reads nothing until it is shown; a script tells of its edits. */}
                <Lazy needed={d.id === active?.id || d.type === 'script'}>
                  <ErrorBoundary
                    where={d.type === 'object' ? `object ${d.kind}` : d.type}
                    title="Вкладка не может быть показана"
                    hint={crashHint[d.type]}
                    onRestart={() => {
                      closing.restarted(d.id);
                    }}
                  >
                    {(restarted) => (
                      <Visible value={!hidden && d.id === active?.id}>
                        {d.type === 'sql' && (
                          <SqlDocView
                            connId={connection.id}
                            profileId={connection.profileId}
                            connName={connection.name}
                            prod={env === 'prod'}
                            doc={d}
                            tabSlot={d.id === active?.id ? querySlot : null}
                            visible={!hidden && d.id === active?.id}
                            focusSeq={focusSeq}
                            initialTx={restarted ? closing.txOf(d.id) : undefined}
                            onPatch={docs.patchSql}
                            onTx={closing.onTx}
                            onBusy={closing.onBusy}
                            onOpenObject={docs.openObject}
                            onDebugBlock={docs.openDebugBlock}
                          />
                        )}
                        {d.type === 'script' && (
                          <ScriptDocView
                            connId={connection.id}
                            prod={env === 'prod'}
                            doc={d}
                            onChange={docs.patchScript}
                            onOpenScript={docs.openScript}
                            onDirty={closing.onEdited}
                            onOpenObject={docs.openObject}
                          />
                        )}
                        {d.type === 'import' && d.table === '' && (
                          <ImportTarget
                            connId={connection.id}
                            onPick={(table) => {
                              docs.setImportTable(d.id, table);
                            }}
                          />
                        )}
                        {d.type === 'import' && d.table !== '' && (
                          <ImportWizard
                            connId={connection.id}
                            table={d.table}
                            prod={env === 'prod'}
                            onDirty={(dirty) => {
                              closing.onEdited(d.id, dirty);
                            }}
                          />
                        )}
                        {d.type === 'search' && (
                          <SearchView
                            connId={connection.id}
                            connections={connections}
                            onOpen={(connId, kind, name, goto) => {
                              if (connId === connection.id) openObject(kind, name, goto);
                              else
                                onOpenIn({
                                  connId,
                                  type: 'object',
                                  kind,
                                  name,
                                  goto,
                                  seq: Date.now(),
                                });
                            }}
                          />
                        )}
                        {d.type === 'compare' && (
                          <CompareView
                            connId={connection.id}
                            connections={connections}
                            onOpenScript={(connId, name, text) => {
                              onOpenIn({ connId, type: 'script', name, text, seq: Date.now() });
                            }}
                          />
                        )}
                        {d.type === 'monitor' && (
                          <MonitorView
                            connId={connection.id}
                            prod={env === 'prod'}
                            readOnly={connection.readOnly}
                            visible={!hidden && d.id === active?.id}
                          />
                        )}
                        {d.type === 'validity' && (
                          <ValidityView
                            connId={connection.id}
                            prod={env === 'prod'}
                            readOnly={connection.readOnly}
                            onOpenObject={docs.openObject}
                          />
                        )}
                        {d.type === 'debug' && (
                          <DebuggerView
                            connId={connection.id}
                            docId={d.id}
                            name={d.name}
                            block={d.block}
                            prod={env === 'prod'}
                            readOnly={connection.readOnly}
                            onBusy={closing.onBusy}
                            onOpenObject={docs.openObject}
                          />
                        )}
                        {d.type === 'object' && (
                          <ObjectView
                            connId={connection.id}
                            docId={d.id}
                            kind={d.kind}
                            name={d.name}
                            goto={d.goto}
                            prod={env === 'prod'}
                            onOpenObject={docs.openObject}
                            onImport={docs.openImport}
                            onRunProcedure={actions.runProcedure}
                            onDebugProcedure={actions.debugProcedure}
                            onRenamed={docs.renameObject}
                            onDirty={closing.onEdited}
                            onClose={docs.close}
                          />
                        )}
                      </Visible>
                    )}
                  </ErrorBoundary>
                </Lazy>
              </div>
            ))}
            {docs.loaded && !active && (
              <EmptyWorkspace
                onNewSql={newSql}
                onNewScript={newScript}
                onOpenScript={openScriptFile}
                onImport={newImport}
                onSearch={openSearch}
              />
            )}
          </div>
        </div>
        {palette.start !== undefined && (
          <Palette
            connId={connection.id}
            profileId={connection.profileId}
            start={palette.start}
            commands={commandEntries(
              connection,
              connections,
              docs.docs,
              props.busyId === connection.id,
              {
                newSql,
                newScript,
                openScript: openScriptFile,
                importData: newImport,
                go,
                snippets: props.onSnippets,
                settings: props.onSettings,
                logs: props.onLogs,
                statistics: () => {
                  actions.statistics('index', '');
                },
                showTab,
              },
              props.commands,
            )}
            onOpenObject={openObject}
            onClose={palette.close}
          />
        )}
        <CloseDialogs closing={closing} docs={docs.docs} />
        <ActionDialog host={host} prod={env === 'prod'} />
      </div>
    </ObjectActions.Provider>
  );
}
