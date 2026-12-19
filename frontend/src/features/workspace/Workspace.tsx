import { useEffect, useState } from 'react';

import { OpenScriptFile } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { ErrorBoundary } from '../../shared/ErrorBoundary';
import { Icon } from '../../shared/Icon';
import { Splitter } from '../../shared/Splitter';
import { useStoredFlag, useStoredSize } from '../../shared/useStoredSize';
import { asEnv } from '../connections/env';
import { CompareView } from '../compare/CompareView';
import { ExplorerPanel } from '../explorer/ExplorerPanel';
import { MonitorView } from '../monitoring/MonitorView';
import { ImportWizard } from '../import/ImportWizard';
import { ObjectView } from '../object-editor/ObjectView';
import { ScriptDocView } from '../script-runner/ScriptDocView';
import { StopScriptDialog } from '../script-runner/StopScriptDialog';
import { SearchView } from '../search/SearchView';
import { SqlDocView } from '../sql-editor/SqlDocView';
import { CloseTxDialog } from './CloseTxDialog';
import { DiscardDialog } from './DiscardDialog';
import { DocTabs } from './DocTabs';
import { type Doc, docTitle, type Goto, useDocs } from './useDocs';
import { useDocClose } from './useDocClose';
import { useExplorerActions } from './useExplorerActions';

// OpenRequest asks a workspace to open an object: from a search in another
// one. seq tells requests apart.
export interface OpenRequest {
  connId: string;
  kind: string;
  name: string;
  goto?: Goto;
  text?: string; // with kind 'script': a new script with this text
  seq: number;
}

interface WorkspaceProps {
  connection: api.Connection;
  connections: api.Connection[]; // all open ones
  openRequest?: OpenRequest;
  onOpenIn: (r: OpenRequest) => void;
  gen: number; // grows on every reconnect
  busy: boolean; // reconnecting
  hidden: boolean;
  onDisconnect: (connId: string) => void;
  onReconnect: (connId: string) => void;
  onDirty: (connId: string, tabs: string[]) => void;
}

// crashHint says what a tab keeps when its view starts again.
const crashHint: Partial<Record<Doc['type'], string>> = {
  sql: 'Текст запросов и транзакция редактора сохраняются, результаты придётся получить заново.',
  script:
    'Текст скрипта сохраняется. Если скрипт выполняется, вкладка снова покажет его ход и кнопку отмены.',
  import: 'Если шла загрузка, она остановлена, незафиксированная пачка отменена.',
  object: 'Правки, которые не были применены, потеряны.',
};

export function Workspace(props: WorkspaceProps) {
  const { connection, connections, openRequest, gen, busy, hidden } = props;
  const { onOpenIn, onDisconnect, onReconnect, onDirty } = props;
  const env = asEnv(connection.env);
  const { server } = connection;
  const docs = useDocs(connection.profileId);
  const closing = useDocClose(connection.id, docs.docs, docs.close);
  const { actions, error, clearError } = useExplorerActions(connection.id, docs);
  const active = docs.active;
  const [treeW, setTreeW] = useStoredSize('explorer', 280, 160, 800);
  const [treeOpen, setTreeOpen] = useStoredFlag('explorer', true);
  const asking = docs.docs.find((d) => d.id === closing.asking);
  const stopping = docs.docs.find((d) => d.id === closing.stopping);
  const [fileError, setFileError] = useState('');

  // The parent asks before a disconnect loses changes in these tabs.
  const dirtyTabs = docs.docs.filter((d) => closing.dirty(d.id)).map(docTitle);
  const dirtyKey = JSON.stringify(dirtyTabs);
  useEffect(() => {
    onDirty(connection.id, JSON.parse(dirtyKey) as string[]);
  }, [connection.id, dirtyKey, onDirty]);

  // A reconnect drops the transactions and cursors of the old connection:
  // the views start afresh from the tab list.
  const { reset } = closing;
  useEffect(() => {
    reset();
  }, [gen, reset]);

  // Objects found by a search of another workspace open here.
  const { openObject, openSearch, openScript } = docs;
  useEffect(() => {
    if (openRequest?.connId !== connection.id) return;
    if (openRequest.text !== undefined) {
      openScript({ name: openRequest.name, path: '', encoding: 'UTF-8', text: openRequest.text });
    } else {
      openObject(openRequest.kind, openRequest.name, openRequest.goto);
    }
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

  return (
    <div className={`workspace env-${env}`} hidden={hidden}>
      {env === 'prod' && (
        <div className="prod-stripe">
          PROD — любые изменения данных и метаданных требуют подтверждения
        </div>
      )}
      <div className="conn-info">
        <span className="conn-server">
          Firebird {server.version} · ODS {server.ods} · кодировка базы {server.charset}
          {connection.readOnly && ' · только чтение'}
          <span className="muted" title="Транзакции SQL-вкладок, правки и загрузки данных">
            {' · '}
            {connection.txMode}
          </span>
        </span>
        <span className="grow" />
        <button type="button" title="Поиск в метаданных (Ctrl+Shift+F)" onClick={openSearch}>
          <Icon name="search" />
          Поиск
        </button>
        <button
          type="button"
          title="Сравнить структуру этой базы с другой открытой"
          onClick={docs.openCompare}
        >
          <Icon name="compare" />
          Сравнить
        </button>
        <button
          type="button"
          title="Подключения, транзакции и запросы на сервере"
          onClick={docs.openMonitor}
        >
          <Icon name="activity" />
          Мониторинг
        </button>
        <button
          type="button"
          disabled={busy}
          title="Переподключиться: закрыть соединение и открыть заново; вкладки остаются"
          aria-label="Переподключиться"
          onClick={() => {
            onReconnect(connection.id);
          }}
        >
          <Icon name="refresh" />
          {busy && 'переподключение…'}
        </button>
        <button
          type="button"
          disabled={busy}
          title="Отключиться: закрыть соединение с базой"
          aria-label="Отключиться"
          onClick={() => {
            onDisconnect(connection.id);
          }}
        >
          <Icon name="eject" />
        </button>
      </div>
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
      <div className="workspace-body">
        <div className="side-pane" style={{ width: treeW }} hidden={!treeOpen}>
          <ErrorBoundary key={gen} where="explorer" title="Дерево объектов не может быть показано">
            {() => <ExplorerPanel connId={connection.id} actions={actions} />}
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
            dirty={closing.dirty}
            onSelect={docs.setActiveId}
            onClose={closing.request}
            onNewSql={() => {
              docs.openSql('SQL', '');
            }}
            onNewScript={() => {
              docs.openScript();
            }}
            onOpenScript={() => {
              OpenScriptFile().then(
                (f: api.ScriptFile | null) => {
                  if (f) docs.openScript(f);
                },
                (e: unknown) => {
                  setFileError(errorText(e));
                },
              );
            }}
          />
          {docs.docs.map((d) => (
            <div key={`${d.id}:${String(gen)}`} className="doc-body" hidden={d.id !== active?.id}>
              <ErrorBoundary
                where={d.type === 'object' ? `object ${d.kind}` : d.type}
                title="Вкладка не может быть показана"
                hint={crashHint[d.type]}
                onRestart={() => {
                  closing.restarted(d.id);
                }}
              >
                {(restarted) => (
                  <>
                    {d.type === 'sql' && (
                      <SqlDocView
                        connId={connection.id}
                        profileId={connection.profileId}
                        prod={env === 'prod'}
                        doc={d}
                        initialTx={restarted ? closing.txOf(d.id) : undefined}
                        onPatch={docs.patchSql}
                        onTx={closing.onTx}
                        onOpenObject={docs.openObject}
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
                    {d.type === 'import' && (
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
                          else onOpenIn({ connId, kind, name, goto, seq: Date.now() });
                        }}
                      />
                    )}
                    {d.type === 'compare' && (
                      <CompareView
                        connId={connection.id}
                        connections={connections}
                        onOpenScript={(connId, name, text) => {
                          onOpenIn({ connId, kind: 'script', name, text, seq: Date.now() });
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
                    {d.type === 'object' && (
                      <ObjectView
                        connId={connection.id}
                        docId={d.id}
                        kind={d.kind}
                        name={d.name}
                        goto={d.goto}
                        prod={env === 'prod'}
                        onOpenObject={docs.openObject}
                        onRenamed={docs.renameObject}
                        onDirty={closing.onEdited}
                        onClose={docs.close}
                      />
                    )}
                  </>
                )}
              </ErrorBoundary>
            </div>
          ))}
          {!active && (
            <div className="empty muted">Откройте объект из дерева или новый SQL-редактор</div>
          )}
        </div>
      </div>
      {(asking?.type === 'object' || asking?.type === 'script' || asking?.type === 'import') && (
        <DiscardDialog
          title={docTitle(asking)}
          message={
            asking.type === 'import'
              ? 'Идёт загрузка: она будет остановлена, незафиксированная пачка отменена.'
              : asking.type === 'script'
                ? 'Скрипт не сохранён в файл, изменения пропадут.'
                : asking.kind === 'table'
                  ? 'Изменения таблицы не применены и пропадут.'
                  : 'Изменения не скомпилированы и пропадут.'
          }
          onDiscard={closing.discard}
          onCancel={closing.cancel}
        />
      )}
      {stopping && (
        <StopScriptDialog
          title={docTitle(stopping)}
          onStop={closing.acceptStop}
          onCancel={closing.cancelStop}
        />
      )}
      {asking?.type === 'sql' && (
        <CloseTxDialog
          title={docTitle(asking)}
          error={closing.error}
          onCommit={closing.commit}
          onRollback={closing.rollback}
          onCancel={closing.cancel}
        />
      )}
    </div>
  );
}
