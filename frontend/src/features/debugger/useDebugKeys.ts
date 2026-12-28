import { type RefObject, useEffect, useRef } from 'react';

// The keys are those of IBExpert.
export type DebugKeys = Partial<Record<'F4' | 'F5' | 'F8' | 'F9', () => void>>;

// useDebugKeys handles the keys of the debugger shown in root. It comes before
// the text editor, which has meanings of its own for some of them.
export function useDebugKeys(root: RefObject<HTMLElement | null>, keys: DebugKeys) {
  const latest = useRef(keys);
  useEffect(() => {
    latest.current = keys;
  });
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return;
      if (!['F4', 'F5', 'F8', 'F9'].includes(e.code)) return;
      const el = root.current;
      if (!el || el.offsetParent === null) return; // another tab is shown
      if (e.target !== document.body && !el.contains(e.target as Node)) return;
      if ((e.target as Element).closest('.modal')) return;
      e.preventDefault();
      e.stopPropagation();
      latest.current[e.code as keyof DebugKeys]?.();
    };
    window.addEventListener('keydown', onKey, true);
    return () => {
      window.removeEventListener('keydown', onKey, true);
    };
  }, [root]);
}
