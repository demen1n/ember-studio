import { useEffect, useRef, useState } from 'react';

import { Icon } from '../../shared/Icon';
import type { api } from '../../wailsjs/go/models';
import { asEnv, envLabel } from './env';
import { filterProfiles, profilePlace, selectedIndex } from './profileFilter';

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
  const [chosen, setChosen] = useState<string>(); // id: the list can change under the choice
  const shown = filterProfiles(profiles, q);
  const sel = selectedIndex(shown, chosen, openProfiles);
  const selectedId = shown[sel]?.id;
  const row = useRef<HTMLLIElement>(null);
  useEffect(() => {
    row.current?.scrollIntoView({ block: 'nearest' });
  }, [selectedId]);

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') setChosen(shown[Math.min(sel + 1, shown.length - 1)]?.id);
    else if (e.key === 'ArrowUp') setChosen(shown[Math.max(sel - 1, 0)]?.id);
    else if (e.key === 'Enter' && shown[sel]) onConnect(shown[sel]);
    else return;
    e.preventDefault();
  };

  return (
    <section
      className="picker"
      onKeyDown={(e) => {
        if (e.key === 'Escape') onClose?.();
      }}
    >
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
              setChosen(undefined);
            }}
            onKeyDown={onKeyDown}
          />
          <ul
            onMouseDown={(e) => {
              e.preventDefault(); // the focus stays in the search: Enter and arrows work
            }}
          >
            {shown.map((p, i) => {
              const env = asEnv(p.env);
              return (
                <li
                  key={p.id}
                  ref={i === sel ? row : undefined}
                  className={i === sel ? 'selected' : undefined}
                  onClick={() => {
                    setChosen(p.id);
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
