import { useCallback, useEffect, useRef, useState } from 'react';
import { isModalOpen } from '../../shared/modals';

// usePalette opens the palette of the visible workspace: Ctrl+P for objects,
// Ctrl+Shift+P for commands. It listens before the editors and the grids.
export function usePalette(enabled: boolean) {
  const [start, setStart] = useState<string>(); // undefined while closed
  const before = useRef<Element>(null); // what had the focus

  useEffect(() => {
    if (!enabled) return;
    const onKey = (e: KeyboardEvent) => {
      if (!(e.ctrlKey || e.metaKey) || e.altKey || e.code !== 'KeyP') return;
      e.preventDefault(); // the browser would print
      e.stopPropagation();
      if (isModalOpen()) return; // a question comes first
      before.current = document.activeElement;
      setStart(e.shiftKey ? '>' : '');
    };
    window.addEventListener('keydown', onKey, true);
    return () => {
      window.removeEventListener('keydown', onKey, true);
    };
  }, [enabled]);

  // What was picked runs after it and may move the focus on.
  const close = useCallback(() => {
    setStart(undefined);
    if (before.current instanceof HTMLElement) before.current.focus();
  }, []);

  return { start, close };
}
