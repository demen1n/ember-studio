import { useEffect, useEffectEvent } from 'react';

import { isModalOpen } from '../../shared/modals';

interface Keys {
  add: () => void; // Ctrl+T
  close?: () => void; // Ctrl+W
}

// useQueryKeys has the keys of the query tabs, wherever the focus is while
// their editor is on the screen. e.code: the same key in any layout.
export function useQueryKeys(enabled: boolean, keys: Keys) {
  const onKey = useEffectEvent((e: KeyboardEvent) => {
    if (e.defaultPrevented || !e.ctrlKey || e.altKey || e.metaKey || e.shiftKey) return;
    const run = e.code === 'KeyT' ? keys.add : e.code === 'KeyW' ? keys.close : undefined;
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
