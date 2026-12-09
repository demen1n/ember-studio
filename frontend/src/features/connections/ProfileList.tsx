import type { api } from '../../wailsjs/go/models';
import { asEnv, envLabel } from './env';

interface ProfileListProps {
  profiles: api.Profile[];
  onConnect: (p: api.Profile) => void;
  onEdit: (p: api.Profile) => void;
  onDelete: (p: api.Profile) => void;
  onNew: () => void;
}

export function ProfileList({ profiles, onConnect, onEdit, onDelete, onNew }: ProfileListProps) {
  return (
    <nav className="profile-list">
      <div className="profile-list-header">
        <span>Подключения</span>
        <button type="button" onClick={onNew} title="Новое подключение">
          +
        </button>
      </div>
      {profiles.length === 0 && <p className="muted">Профилей пока нет</p>}
      <ul>
        {profiles.map((p) => {
          const env = asEnv(p.env);
          return (
            <li
              key={p.id}
              onDoubleClick={() => {
                onConnect(p);
              }}
            >
              <span className={`env-badge env-${env}`}>{envLabel[env]}</span>
              <span className="profile-name" title={`${p.host}:${String(p.port)} ${p.database}`}>
                {p.name}
                {p.readOnly && <span className="muted"> (RO)</span>}
              </span>
              <span className="profile-actions">
                <button
                  type="button"
                  onClick={() => {
                    onConnect(p);
                  }}
                  title="Подключиться"
                >
                  ▶
                </button>
                <button
                  type="button"
                  onClick={() => {
                    onEdit(p);
                  }}
                  title="Изменить"
                >
                  ✎
                </button>
                <button
                  type="button"
                  onClick={() => {
                    onDelete(p);
                  }}
                  title="Удалить"
                >
                  ✕
                </button>
              </span>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
