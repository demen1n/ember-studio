import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { asEnv } from '../connections/env';
import { ResultGrid, type Row } from '../results/ResultGrid';
import { SqlEditor } from '../sql-editor/SqlEditor';

// Placeholder data until the SQL editor runs real queries (M3).
const demoColumns = [{ field: 'ID' }, { field: 'NAME' }];
const demoRows: Row[] = [{ ID: 1, NAME: 'результаты запросов появятся на этапе M3' }];

interface WorkspaceProps {
  connection: api.Connection;
}

export function Workspace({ connection }: WorkspaceProps) {
  const [sql, setSql] = useState('select * from rdb$database;\n');
  const env = asEnv(connection.env);
  const { server } = connection;

  return (
    <div className={`workspace env-${env}`}>
      {env === 'prod' && (
        <div className="prod-stripe">
          PROD — любые изменения данных и метаданных требуют подтверждения
        </div>
      )}
      <div className="conn-info">
        Firebird {server.version} · ODS {server.ods} · кодировка базы {server.charset}
        {connection.readOnly && ' · только чтение'}
      </div>
      <section className="workspace-editor">
        <SqlEditor value={sql} onChange={setSql} />
      </section>
      <section className="workspace-results">
        <ResultGrid columns={demoColumns} rows={demoRows} />
      </section>
    </div>
  );
}
