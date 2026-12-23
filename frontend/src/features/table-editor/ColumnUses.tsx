import { useEffect, useState } from 'react';

import { Dependencies } from '../../wailsjs/go/api/App';
import type { meta } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { kindTitles } from '../object-editor/kindTitles';
import { columnParts } from './columnView';
import type { Column, Table } from './model';

interface ColumnUsesProps {
  connId: string;
  base: Table | null; // on the server; null for a new table
  table: Table;
  column: Column;
  onOpen: (kind: string, name: string) => void;
}

// ColumnUses tells where a column is used: in the table itself, then in the
// objects of the database (RDB$DEPENDENCIES). The latter are read once for
// the table, not for each column.
export function ColumnUses({ connId, base, table, column, onOpen }: ColumnUsesProps) {
  const [deps, setDeps] = useState<{ base: Table; usedBy: meta.Dependency[] }>();
  const [error, setError] = useState('');

  useEffect(() => {
    if (!base) return;
    let stale = false;
    Dependencies(connId, 'table', base.name).then(
      (d) => {
        if (stale) return;
        setDeps({ base, usedBy: d.usedBy });
        setError('');
      },
      (e: unknown) => {
        if (!stale) setError(errorText(e));
      },
    );
    return () => {
      stale = true;
    };
  }, [connId, base]);

  const parts = columnParts(table, column.name);
  const existing = base !== null && column.origName !== '';
  const loading = existing && !error && deps?.base !== base;
  const objects = existing
    ? (deps?.usedBy ?? []).filter((d) => d.fields?.includes(column.origName))
    : [];

  return (
    <div className="te-uses">
      <div className="muted">Где используется</div>
      {parts.map((p) => (
        <div key={p}>{p}</div>
      ))}
      {objects.map((d) => (
        <div key={`${d.kind}:${d.name}`}>
          <button
            type="button"
            className="link"
            onClick={() => {
              onOpen(d.kind, d.name);
            }}
          >
            {d.name}
          </button>{' '}
          <span className="muted">{kindTitles[d.kind] ?? d.kind}</span>
        </div>
      ))}
      {error && <div className="status-error">{error}</div>}
      {loading && <div className="muted">Загрузка…</div>}
      {!loading && !error && parts.length + objects.length === 0 && (
        <div className="muted">Нигде</div>
      )}
    </div>
  );
}
