import { type RefObject, useEffect } from 'react';

// useRunKeys handles F9 (run) and Ctrl+F9 (prepare) outside the text editor,
// which has its own: in the result of the query tab root, and when nothing has
// the focus, as after a run from the grid, whose cells are drawn anew.
export function useRunKeys(
  root: RefObject<HTMLElement | null>,
  enabled: boolean,
  run: () => void,
  prepare: () => void,
) {
  useEffect(() => {
    if (!enabled) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.code !== 'F9' || e.altKey || e.shiftKey || e.defaultPrevented) return;
      const el = root.current;
      if (!el || el.offsetParent === null) return; // another tab is shown
      if (e.target !== document.body && !el.contains(e.target as Node)) return;
      e.preventDefault();
      if (e.ctrlKey || e.metaKey) prepare();
      else run();
    };
    window.addEventListener('keydown', onKey);
    return () => {
      window.removeEventListener('keydown', onKey);
    };
  }, [root, enabled, run, prepare]);
}
