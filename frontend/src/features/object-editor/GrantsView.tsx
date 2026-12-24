import { EmptyState } from '../../shared/EmptyState';
import { LoadError } from '../../shared/LoadError';
import { useLoaded } from '../../shared/useLoaded';
import { Grants } from '../../wailsjs/go/api/App';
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

// GrantsView lists who may do what with an object. Read only.
export function GrantsView({ connId, kind, name }: GrantsViewProps) {
  const key = name && [connId, kind, name].join('\n');
  const { value, error, busy, retry } = useLoaded(connId, key, () => Grants(connId, kind, name));

  if (!name) return <EmptyState>Объект ещё не создан</EmptyState>;
  if (error) return <LoadError error={error} busy={busy} onRetry={retry} />;
  if (!value) return <EmptyState />;
  const { rows, script } = value;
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
