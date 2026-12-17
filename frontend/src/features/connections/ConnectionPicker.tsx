import { useState } from 'react';

import { Icon } from '../../shared/Icon';
import type { api } from '../../wailsjs/go/models';
import { asEnv, envLabel } from './env';
import { filterProfiles, profilePlace } from './profileFilter';

interface ConnectionPickerProps {
  profiles: api.Profile[];
  openProfiles: string[]; // ids of the profiles connected now
  onConnect: (p: api.Profile) => void;
  onEdit: (p: api.Profile) => void;
  onDelete: (p: api.Profile) => void;
  onNew: () => void;
  onClose?: () => void; // in a dialog
}

// ConnectionPicker lists the saved connections: the start screen, and the
// dialog that opens one more. Enter or a double click connects.
export function ConnectionPicker(props: ConnectionPickerProps) {
  const { profiles, openProfiles, onConnect, onEdit, onDelete, onNew, onClose } = props;
  const [q, setQ] = useState('');
  // Enter on a fresh list opens something new, not the same base again.
  const [selected, setSelected] = useState(() =>
    Math.max(
      0,
      profiles.findIndex((p) => !openProfiles.includes(p.id)),
    ),
  );
  const shown = filterProfiles(profiles, q);
  const sel = Math.min(selected, shown.length - 1);

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape' && onClose) onClose();
    else if (e.key === 'ArrowDown') setSelected(Math.min(sel + 1, shown.length - 1));
    else if (e.key === 'ArrowUp') setSelected(Math.max(sel - 1, 0));
    else if (e.key === 'Enter' && shown[sel]) onConnect(shown[sel]);
    else return;
    e.preventDefault();
  };

  return (
    <section className="picker">
      <div className="picker-head">
        <h1>{profiles.length > 0 ? 'Подключиться к базе' : 'Начните с подключения'}</h1>
        <span className="grow" />
        {profiles.length > 0 && (
          <button type="button" className="picker-new" onClick={onNew}>
            Новое подключение
          </button>
        )}
        {onClose && (
          <button type="button" className="icon" title="Закрыть (Esc)" onClick={onClose}>
            <Icon name="close" />
          </button>
        )}
      </div>
      {profiles.length === 0 ? (
        <div className="picker-empty">
          <p className="muted">
            Укажите сервер, путь к базе и её назначение: dev, test или PROD. На PROD каждое
            изменение нужно подтвердить.
          </p>
          <button type="button" className="primary picker-new" onClick={onNew}>
            Новое подключение
          </button>
        </div>
      ) : (
        <>
          <input
            type="search"
            autoFocus
            placeholder="Название, сервер или путь к базе"
            value={q}
            onChange={(e) => {
              setQ(e.target.value);
              setSelected(0);
            }}
            onKeyDown={onKeyDown}
          />
          <ul>
            {shown.map((p, i) => {
              const env = asEnv(p.env);
              return (
                <li
                  key={p.id}
                  className={i === sel ? 'selected' : undefined}
                  onClick={() => {
                    setSelected(i);
                  }}
                  onDoubleClick={() => {
                    onConnect(p);
                  }}
                >
                  <span className={`env-badge env-${env}`}>{envLabel[env]}</span>
                  <span className="picker-text">
                    <span className="picker-name">
                      {p.name}
                      {p.readOnly && <span className="muted"> · только чтение</span>}
                      {openProfiles.includes(p.id) && <span className="muted"> · открыто</span>}
                    </span>
                    <span className="muted picker-place">{profilePlace(p)}</span>
                  </span>
                  <span
                    className="picker-actions"
                    onDoubleClick={(e) => {
                      e.stopPropagation();
                    }}
                  >
                    <button
                      type="button"
                      className="link"
                      onClick={() => {
                        onEdit(p);
                      }}
                    >
                      Изменить
                    </button>
                    <button
                      type="button"
                      className="link"
                      onClick={() => {
                        onDelete(p);
                      }}
                    >
                      Удалить
                    </button>
                    <button
                      type="button"
                      className={i === sel ? 'primary' : undefined}
                      onClick={() => {
                        onConnect(p);
                      }}
                    >
                      Подключиться
                    </button>
                  </span>
                </li>
              );
            })}
          </ul>
          {shown.length === 0 && <p className="muted">Ничего не найдено</p>}
        </>
      )}
    </section>
  );
}
