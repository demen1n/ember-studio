import { EmptyState } from '../../shared/EmptyState';

import { Dependencies } from '../../wailsjs/go/api/App';
import type { meta } from '../../wailsjs/go/models';
import { LoadError } from '../../shared/LoadError';
import { useLoaded } from '../../shared/useLoaded';
import { kindTitles } from './kindTitles';

interface DepsViewProps {
  connId: string;
  kind: string;
  name: string;
  revision: string; // reload when it changes, e.g. after a compile
  onOpen: (kind: string, name: string) => void;
}

// DepsView lists what uses an object and what it uses (RDB$DEPENDENCIES).
export function DepsView({ connId, kind, name, revision, onOpen }: DepsViewProps) {
  const key = name && [connId, kind, name, revision].join('\n');
  const {
    value: deps,
    error,
    busy,
    retry,
  } = useLoaded(connId, key, () => Dependencies(connId, kind, name));

  if (!name) return <EmptyState>Объект ещё не создан</EmptyState>;
  if (error) return <LoadError error={error} busy={busy} onRetry={retry} />;
  if (!deps) return <EmptyState />;

  const list = (title: string, items: meta.Dependency[]) => (
    <div className="deps-list">
      <h3>
        {title} <span className="muted">({items.length})</span>
      </h3>
      {items.length === 0 && <div className="muted">Нет</div>}
      {items.map((d) => (
        <div key={`${d.kind}:${d.name}`} className="deps-item">
          <button
            type="button"
            className="link"
            onClick={() => {
              onOpen(d.kind, d.name);
            }}
          >
            {d.name}
          </button>{' '}
          <span className="muted">
            {kindTitles[d.kind] ?? d.kind}
            {d.fields && d.fields.length > 0 && `: ${d.fields.join(', ')}`}
          </span>
        </div>
      ))}
    </div>
  );

  return (
    <div className="deps-view">
      {list('Используется в', deps.usedBy)}
      {list('Использует', deps.uses)}
    </div>
  );
}
