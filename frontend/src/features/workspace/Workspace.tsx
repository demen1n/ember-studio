import type { api } from '../../wailsjs/go/models';
import { asEnv } from '../connections/env';
import { ExplorerPanel } from '../explorer/ExplorerPanel';
import { ObjectView } from '../object-editor/ObjectView';
import { SqlEditor } from '../sql-editor/SqlEditor';
import { DocTabs } from './DocTabs';
import { useDocs } from './useDocs';
import { useExplorerActions } from './useExplorerActions';

interface WorkspaceProps {
  connection: api.Connection;
  hidden: boolean;
}

export function Workspace({ connection, hidden }: WorkspaceProps) {
  const env = asEnv(connection.env);
  const { server } = connection;
  const docs = useDocs();
  const { actions, error, clearError } = useExplorerActions(connection.id, docs);
  const active = docs.active;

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
            onSelect={docs.setActiveId}
            onClose={docs.close}
            onNewSql={() => {
              docs.openSql('SQL', '');
            }}
          />
          <div className="doc-body">
            {active?.type === 'sql' && (
              <SqlEditor
                key={active.id}
                value={active.text}
                onChange={(text) => {
                  docs.setText(active.id, text);
                }}
              />
            )}
            {active?.type === 'object' && (
              <ObjectView
                key={active.id}
                connId={connection.id}
                kind={active.kind}
                name={active.name}
              />
            )}
            {!active && (
              <div className="empty muted">Откройте объект из дерева или новый SQL-редактор</div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
