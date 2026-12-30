import { useEffect, useMemo, useState } from 'react';

import { errorText } from '../../shared/errors';
import { Explorer } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { useFavorites } from '../explorer/useFavorites';
import { objectEntries } from './entries';
import type { OpenObject } from '../workspace/goto';
import { PickBox } from './PickBox';
import { best, type Entry } from './rank';

interface PaletteProps {
  connId: string;
  profileId: string;
  start: string; // ">" for commands
  commands: Entry[];
  tabs: (Entry & { object?: string })[]; // open ones but the shown one
  onOpenObject: OpenObject;
  onClose: () => void;
}

const maxShown = 100;

// Palette finds an open tab or an object of the database by a part of its
// name and, after ">", a command.
export function Palette({
  connId,
  profileId,
  start,
  commands,
  tabs,
  onOpenObject,
  onClose,
}: PaletteProps) {
  const { favorites } = useFavorites(profileId);
  const [text, setText] = useState(start);
  const [tree, setTree] = useState<api.Explorer>();
  const [error, setError] = useState('');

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
  const shown = useMemo(() => {
    if (isCommand) return best(commands, text.slice(1), maxShown);
    const open = new Set(tabs.map((t) => t.object));
    const rest = objects.filter((o) => !open.has(o.key));
    return best([...tabs.map((t) => ({ ...t, hint: 'открыта' })), ...rest], text, maxShown);
  }, [commands, isCommand, objects, tabs, text]);
  const empty = isCommand || tree ? 'Ничего не найдено' : error || 'Загрузка метаданных…';

  return (
    <PickBox
      label="Переход к объекту и команды"
      placeholder="Имя объекта или вкладки, > — команды"
      text={text}
      onText={setText}
      entries={shown}
      empty={empty}
      onClose={onClose}
    />
  );
}
