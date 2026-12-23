import { useEffect, useState } from 'react';

import { EmptyState } from '../../shared/EmptyState';
import { errorText } from '../../shared/errors';
import { Grants } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';

interface GrantsViewProps {
  connId: string;
  kind: string;
  name: string;
}

const granteeTitles: Record<string, string> = {
  user: 'пользователь',
  role: 'роль',
  procedure: 'процедура',
  function: 'функция',
  package: 'пакет',
  trigger: 'триггер',
  view: 'представление',
  'system privilege': 'системная привилегия',
};

interface Loaded {
  of: string;
  grants?: api.ObjectGrants;
  error?: string;
}

// GrantsView lists who may do what with an object. Read only.
export function GrantsView({ connId, kind, name }: GrantsViewProps) {
  const of = `${connId}/${kind}/${name}`;
  const [loaded, setLoaded] = useState<Loaded>();

  useEffect(() => {
    if (!name) return;
    let current = true; // a late answer must not replace the next object
    Grants(connId, kind, name).then(
      (grants) => {
        if (current) setLoaded({ of, grants });
      },
      (e: unknown) => {
        if (current) setLoaded({ of, error: errorText(e) });
      },
    );
    return () => {
      current = false;
    };
  }, [connId, kind, name, of]);

  if (!name) return <EmptyState>Объект ещё не создан</EmptyState>;
  if (loaded?.of !== of) return <EmptyState />;
  if (loaded.error) return <div className="tree-error">{loaded.error}</div>;
  const { rows, script } = loaded.grants ?? { rows: [], script: '' };
  if (rows.length === 0) {
    return (
      <EmptyState>Права никому не выданы: доступ есть у владельца и администратора</EmptyState>
    );
  }
  return (
    <div className="grants-view">
      <div className="toolbar">
        <span className="muted">Права владельца не показаны: он получает их от сервера сам</span>
        <span className="grow" />
        <button
          type="button"
          onClick={() => {
            void ClipboardSetText(script);
          }}
        >
          Копировать GRANT
        </button>
      </div>
      <div className="te-scroll">
        <table className="te-grid grants-grid">
          <thead>
            <tr>
              <th>Кому</th>
              <th>Кто это</th>
              <th>Права</th>
              <th title="Может передать эти права другим">GRANT OPTION</th>
              <th>Кем выданы</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((g, i) => (
              <tr key={i}>
                <td>{g.grantee}</td>
                <td className="muted">{granteeTitles[g.kind] ?? g.kind}</td>
                <td className="type">{g.privileges.join(', ')}</td>
                <td>{g.option ? 'да' : ''}</td>
                <td className="muted">{g.grantors.join(', ')}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
