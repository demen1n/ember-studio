import { Dependencies } from '../../wailsjs/go/api/App';
import { LoadError } from '../../shared/LoadError';
import { useLoaded } from '../../shared/useLoaded';
import { depOrigin } from '../object-editor/dependency';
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
  const baseName = base?.name ?? '';
  const {
    value: deps,
    error,
    busy,
    retry,
  } = useLoaded(connId, baseName && `${connId}\n${baseName}`, () =>
    Dependencies(connId, 'table', baseName),
  );

  const parts = columnParts(table, column.name);
  const existing = base !== null && column.origName !== '';
  const loading = existing && !error && !deps;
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
          {d.known ? (
            <button
              type="button"
              className="link"
              onClick={() => {
                onOpen(d.kind, d.name);
              }}
            >
              {d.name}
            </button>
          ) : (
            <span>{d.name}</span>
          )}{' '}
          <span className="muted">{depOrigin(d)}</span>
        </div>
      ))}
      {error && <LoadError error={error} busy={busy} onRetry={retry} />}
      {loading && <div className="muted">Загрузка…</div>}
      {!loading && !error && parts.length + objects.length === 0 && (
        <div className="muted">Нигде</div>
      )}
    </div>
  );
}
