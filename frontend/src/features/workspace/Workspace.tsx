import { useEffect, useState } from 'react';

import { OpenScriptFile } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { Splitter } from '../../shared/Splitter';
import { useStoredFlag, useStoredSize } from '../../shared/useStoredSize';
import { asEnv } from '../connections/env';
import { ExplorerPanel } from '../explorer/ExplorerPanel';
import { ImportWizard } from '../import/ImportWizard';
import { ObjectView } from '../object-editor/ObjectView';
import { ScriptDocView } from '../script-runner/ScriptDocView';
import { SqlDocView } from '../sql-editor/SqlDocView';
import { CloseTxDialog } from './CloseTxDialog';
import { DiscardDialog } from './DiscardDialog';
import { DocTabs } from './DocTabs';
import { docTitle, useDocs } from './useDocs';
import { useDocClose } from './useDocClose';
import { useExplorerActions } from './useExplorerActions';

interface WorkspaceProps {
  connection: api.Connection;
  gen: number; // grows on every reconnect
  busy: boolean; // reconnecting
  hidden: boolean;
  onDisconnect: (connId: string) => void;
  onReconnect: (connId: string) => void;
  onDirty: (connId: string, tabs: string[]) => void;
}

export function Workspace(props: WorkspaceProps) {
  const { connection, gen, busy, hidden, onDisconnect, onReconnect, onDirty } = props;
  const env = asEnv(connection.env);
  const { server } = connection;
  const docs = useDocs(connection.profileId);
  const closing = useDocClose(connection.id, docs.docs, docs.close);
  const { actions, error, clearError } = useExplorerActions(connection.id, docs);
  const active = docs.active;
  const [treeW, setTreeW] = useStoredSize('explorer', 280, 160, 800);
  const [treeOpen, setTreeOpen] = useStoredFlag('explorer', true);
  const asking = docs.docs.find((d) => d.id === closing.asking);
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

  return (
    <div className={`workspace env-${env}`} hidden={hidden}>
      {env === 'prod' && (
        <div className="prod-stripe">
          PROD — любые изменения данных и метаданных требуют подтверждения
        </div>
      )}
      <div className="conn-info">
        <span>
          Firebird {server.version} · ODS {server.ods} · кодировка базы {server.charset}
          {connection.readOnly && ' · только чтение'}
          <span className="muted" title="Транзакции SQL-вкладок, правки и загрузки данных">
            {' · '}
            {connection.txMode}
          </span>
        </span>
        <span className="grow" />
        <button
          type="button"
          disabled={busy}
          title="Закрыть соединение и открыть заново; вкладки остаются"
          onClick={() => {
            onReconnect(connection.id);
          }}
        >
          {busy ? 'переподключение…' : '↻ Переподключиться'}
        </button>
        <button
          type="button"
          disabled={busy}
          title="Закрыть соединение с базой"
          onClick={() => {
            onDisconnect(connection.id);
          }}
        >
          ⏏ Отключиться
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
          <ExplorerPanel key={gen} connId={connection.id} actions={actions} />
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
              {d.type === 'sql' && (
                <SqlDocView
                  connId={connection.id}
                  profileId={connection.profileId}
                  prod={env === 'prod'}
                  doc={d}
                  onText={docs.setText}
                  onTx={closing.onTx}
                  onAutorunDone={docs.clearAutorun}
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
              {d.type === 'object' && (
                <ObjectView
                  connId={connection.id}
                  docId={d.id}
                  kind={d.kind}
                  name={d.name}
                  prod={env === 'prod'}
                  onOpenObject={docs.openObject}
                  onRenamed={docs.renameObject}
                  onDirty={closing.onEdited}
                  onClose={docs.close}
                />
              )}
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
