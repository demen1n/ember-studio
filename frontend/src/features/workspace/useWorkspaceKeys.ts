import { useEffect, useEffectEvent } from 'react';

import { isModalOpen } from '../../shared/modals';

interface Keys {
  search: () => void; // Ctrl+Shift+F
  reopen: () => void; // Ctrl+Shift+T
}

// useWorkspaceKeys has the keys of the visible workspace that work anywhere in
// it, before the editors see them.
export function useWorkspaceKeys(enabled: boolean, keys: Keys) {
  const onKey = useEffectEvent((e: KeyboardEvent) => {
    if (!(e.ctrlKey || e.metaKey) || !e.shiftKey || e.altKey) return;
    const run = e.code === 'KeyF' ? keys.search : e.code === 'KeyT' ? keys.reopen : undefined;
    if (!run) return;
    e.preventDefault();
    e.stopPropagation();
    if (!isModalOpen()) run();
  });
  useEffect(() => {
    if (!enabled) return;
    const key = (e: KeyboardEvent) => {
      onKey(e);
    };
    window.addEventListener('keydown', key, true);
    return () => {
      window.removeEventListener('keydown', key, true);
    };
  }, [enabled]);
}
