import { useEffect, useState } from 'react';

import { SqlEditor } from '../features/sql-editor/SqlEditor';
import { ResultGrid, type Row } from '../features/results/ResultGrid';
import { Version } from '../wailsjs/go/api/App';
import './App.css';

// Placeholder data until the SQL editor runs real queries (M3).
const demoColumns = [{ field: 'ID' }, { field: 'NAME' }];
const demoRows: Row[] = [
  { ID: 1, NAME: 'Monaco и AG Grid собраны локально' },
  { ID: 2, NAME: null },
];

export function App() {
  const [sql, setSql] = useState('select * from rdb$database;\n');
  const [version, setVersion] = useState('');

  useEffect(() => {
    Version()
      .then(setVersion)
      .catch(() => {
        setVersion('?');
      });
  }, []);

  return (
    <div className="app">
      <header className="app-header">fbstudio {version}</header>
      <main className="app-main">
        <section className="app-editor">
          <SqlEditor value={sql} onChange={setSql} />
        </section>
        <section className="app-results">
          <ResultGrid columns={demoColumns} rows={demoRows} />
        </section>
      </main>
    </div>
  );
}
