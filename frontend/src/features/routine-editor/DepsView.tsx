import { useEffect, useState } from 'react';

import { Dependencies } from '../../wailsjs/go/api/App';
import type { meta } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';

interface DepsViewProps {
  connId: string;
  kind: string;
  name: string;
  revision: string; // reload when it changes, e.g. after a compile
  onOpen: (kind: string, name: string) => void;
}

const kindTitles: Record<string, string> = {
  table: 'таблица',
  view: 'представление',
  procedure: 'процедура',
  function: 'функция',
  package: 'пакет',
  trigger: 'триггер',
  generator: 'генератор',
  exception: 'исключение',
  domain: 'домен',
};

// DepsView lists what uses an object and what it uses (RDB$DEPENDENCIES).
export function DepsView({ connId, kind, name, revision, onOpen }: DepsViewProps) {
  const [deps, setDeps] = useState<meta.Dependencies>();
  const [error, setError] = useState('');

  useEffect(() => {
    if (!name) return;
    Dependencies(connId, kind, name).then(
      (d) => {
        setDeps(d);
        setError('');
      },
      (e: unknown) => {
        setError(errorText(e));
      },
    );
  }, [connId, kind, name, revision]);

  if (!name) return <div className="empty muted">Объект ещё не создан</div>;
  if (error) return <div className="tree-error">{error}</div>;
  if (!deps) return <div className="empty muted">загрузка…</div>;

  const list = (title: string, items: meta.Dependency[]) => (
    <div className="deps-list">
      <h3>
        {title} <span className="muted">({items.length})</span>
      </h3>
      {items.length === 0 && <div className="muted">нет</div>}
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
