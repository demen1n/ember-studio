import { type KeyboardEvent, useEffect, useMemo, useRef, useState } from 'react';

import { errorText } from '../../shared/errors';
import { Icon } from '../../shared/Icon';
import { kindIcon } from '../../shared/kindIcon';
import { Explorer } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { useFavorites } from '../explorer/useFavorites';
import { objectEntries } from './entries';
import type { OpenObject } from '../workspace/goto';
import { best, type Entry } from './rank';

interface PaletteProps {
  connId: string;
  profileId: string;
  start: string; // ">" for commands
  commands: Entry[];
  onOpenObject: OpenObject;
  onClose: () => void;
}

const maxShown = 100;

// Palette finds an object of the database by a part of its name and, after
// ">", a command or an open tab.
export function Palette({
  connId,
  profileId,
  start,
  commands,
  onOpenObject,
  onClose,
}: PaletteProps) {
  const { favorites } = useFavorites(profileId);
  const [text, setText] = useState(start);
  const [chosen, setChosen] = useState(0);
  const [tree, setTree] = useState<api.Explorer>();
  const [error, setError] = useState('');
  const row = useRef<HTMLLIElement>(null);

  useEffect(() => {
    let closed = false;
    Explorer(connId).then(
      (t) => {
        if (!closed) setTree(t);
      },
      (e: unknown) => {
        if (!closed) setError(errorText(e));
      },
    );
    return () => {
      closed = true;
    };
  }, [connId]);

  const isCommand = text.startsWith('>');
  const objects = useMemo(
    () => (tree ? objectEntries(tree, favorites, onOpenObject) : []),
    [tree, favorites, onOpenObject],
  );
  const shown = useMemo(
    () => best(isCommand ? commands : objects, isCommand ? text.slice(1) : text, maxShown),
    [commands, isCommand, objects, text],
  );
  useEffect(() => {
    row.current?.scrollIntoView({ block: 'nearest' });
  }, [chosen]);

  const pick = (e: Entry | undefined) => {
    if (!e) return;
    onClose();
    e.run();
  };
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'ArrowDown') setChosen(Math.min(chosen + 1, Math.max(shown.length - 1, 0)));
    else if (e.key === 'ArrowUp') setChosen(Math.max(chosen - 1, 0));
    else if (e.key === 'Enter') pick(shown[chosen]);
    else if (e.key === 'Escape') onClose();
    // The field is all there is to focus: Tab stays in it.
    else if (e.key !== 'Tab') return;
    e.preventDefault();
    e.stopPropagation();
  };
  const empty = isCommand || tree ? 'Ничего не найдено' : error || 'Загрузка метаданных…';

  return (
    <div
      className="modal-backdrop palette-backdrop"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className="modal palette" role="dialog" aria-label="Переход к объекту и команды">
        <input
          autoFocus
          spellCheck={false}
          role="combobox"
          aria-expanded
          aria-controls="palette-list"
          placeholder="Имя объекта, > — команды"
          value={text}
          onChange={(e) => {
            setText(e.target.value);
            setChosen(0);
          }}
          onKeyDown={onKeyDown}
        />
        <ul
          id="palette-list"
          role="listbox"
          onMouseDown={(e) => {
            e.preventDefault(); // the focus stays in the field
          }}
        >
          {shown.map((e, i) => {
            const icon = e.icon === undefined ? undefined : kindIcon(e.icon);
            return (
              <li
                key={e.key}
                ref={i === chosen ? row : undefined}
                role="option"
                aria-selected={i === chosen}
                className={i === chosen ? 'selected' : undefined}
                onClick={() => {
                  pick(e);
                }}
              >
                {icon && <Icon name={icon} size={14} />}
                <span className="palette-label">{e.label}</span>
                <span className="muted">{e.detail}</span>
                <span className="grow" />
                {e.hint && <span className="muted">{e.hint}</span>}
              </li>
            );
          })}
          {shown.length === 0 && <li className="muted">{empty}</li>}
        </ul>
      </div>
    </div>
  );
}
