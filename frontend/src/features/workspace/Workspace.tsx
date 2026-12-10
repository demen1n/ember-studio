import type { api } from '../../wailsjs/go/models';
import { asEnv } from '../connections/env';
import { ExplorerPanel } from '../explorer/ExplorerPanel';
import { ObjectView } from '../object-editor/ObjectView';
import { SqlDocView } from '../sql-editor/SqlDocView';
import { CloseTxDialog } from './CloseTxDialog';
import { DiscardDialog } from './DiscardDialog';
import { DocTabs } from './DocTabs';
import { docTitle, useDocs } from './useDocs';
import { useDocClose } from './useDocClose';
import { useExplorerActions } from './useExplorerActions';

interface WorkspaceProps {
  connection: api.Connection;
  hidden: boolean;
}

export function Workspace({ connection, hidden }: WorkspaceProps) {
  const env = asEnv(connection.env);
  const { server } = connection;
  const docs = useDocs(connection.profileId);
  const closing = useDocClose(connection.id, docs.docs, docs.close);
  const { actions, error, clearError } = useExplorerActions(connection.id, docs);
  const active = docs.active;
  const asking = docs.docs.find((d) => d.id === closing.asking);

  return (
    <div className={`workspace env-${env}`} hidden={hidden}>
      {env === 'prod' && (
        <div className="prod-stripe">
          PROD — любые изменения данных и метаданных требуют подтверждения
        </div>
      )}
      <div className="conn-info">
        Firebird {server.version} · ODS {server.ods} · кодировка базы {server.charset}
        {connection.readOnly && ' · только чтение'}
      </div>
      {error && (
        <div className="error-banner" onClick={clearError}>
          {error}
        </div>
      )}
      <div className="workspace-body">
        <ExplorerPanel connId={connection.id} actions={actions} />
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
          />
          {docs.docs.map((d) => (
            <div key={d.id} className="doc-body" hidden={d.id !== active?.id}>
              {d.type === 'sql' ? (
                <SqlDocView
                  connId={connection.id}
                  profileId={connection.profileId}
                  doc={d}
                  onText={docs.setText}
                  onTx={closing.onTx}
                  onAutorunDone={docs.clearAutorun}
                  onOpenObject={docs.openObject}
                />
              ) : (
                <ObjectView
                  connId={connection.id}
                  docId={d.id}
                  kind={d.kind}
                  name={d.name}
                  onOpenObject={docs.openObject}
                  onRenamed={docs.renameObject}
                  onDirty={closing.onEdited}
                />
              )}
            </div>
          ))}
          {!active && (
            <div className="empty muted">Откройте объект из дерева или новый SQL-редактор</div>
          )}
        </div>
      </div>
      {asking?.type === 'object' && (
        <DiscardDialog
          title={docTitle(asking)}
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
