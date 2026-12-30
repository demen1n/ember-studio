import { useEffect, useEffectEvent } from 'react';

import { isModalOpen } from '../../shared/modals';

interface Keys {
  search: () => void; // Ctrl+Shift+F
  reopen: () => void; // Ctrl+Shift+T
  list: () => void; // Ctrl+E
  step: (by: -1 | 1) => void; // Ctrl+Tab, Ctrl+PgDn; with Shift or PgUp back
  // Ctrl+W; undefined leaves it to the SQL editor, which closes a query.
  close?: () => void;
}

// commandOf uses e.code: the same key in any keyboard layout.
function commandOf(e: KeyboardEvent, keys: Keys): (() => void) | undefined {
  if (e.altKey || !(e.ctrlKey || e.metaKey)) return undefined;
  if (e.shiftKey && e.code === 'KeyF') return keys.search;
  if (e.shiftKey && e.code === 'KeyT') return keys.reopen;
  if (e.metaKey) return undefined;
  const go = (by: -1 | 1) => () => {
    keys.step(by);
  };
  if (e.code === 'Tab') return go(e.shiftKey ? -1 : 1);
  if (e.shiftKey) return undefined;
  if (e.code === 'KeyE') return keys.list;
  if (e.code === 'PageDown') return go(1);
  if (e.code === 'PageUp') return go(-1);
  return e.code === 'KeyW' ? keys.close : undefined;
}

// useWorkspaceKeys has the keys of the visible workspace that work anywhere in
// it, before the editors see them.
export function useWorkspaceKeys(enabled: boolean, keys: Keys) {
  const onKey = useEffectEvent((e: KeyboardEvent) => {
    const run = e.defaultPrevented ? undefined : commandOf(e, keys);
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
