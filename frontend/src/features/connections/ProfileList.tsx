import type { api } from '../../wailsjs/go/models';
import { asEnv, envLabel } from './env';
import { Icon } from '../../shared/Icon';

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
          <Icon name="plus" />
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
                {p.readOnly && <span className="ro">RO</span>}
              </span>
              <span className="profile-actions">
                <button
                  type="button"
                  onClick={() => {
                    onConnect(p);
                  }}
                  title="Подключиться"
                >
                  <Icon name="play" size={14} />
                </button>
                <button
                  type="button"
                  onClick={() => {
                    onEdit(p);
                  }}
                  title="Изменить"
                >
                  <Icon name="edit" size={14} />
                </button>
                <button
                  type="button"
                  onClick={() => {
                    onDelete(p);
                  }}
                  title="Удалить"
                >
                  <Icon name="close" size={14} />
                </button>
              </span>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
