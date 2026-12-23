import { useCallback, useEffect, useEffectEvent, useRef } from 'react';

import type { Doc } from './useDocs';
import { noVisits, stepped, visited, visitOf } from './visits';

// On a Mac Option with an arrow moves the cursor by a word.
const mac = navigator.userAgent.includes('Macintosh');
const inText = (t: EventTarget | null) =>
  t instanceof Element && !!t.closest('input, textarea, .monaco-editor');

// useVisits goes back and ahead over the tabs shown before: Alt+Left and
// Alt+Right, the side buttons of a mouse.
export function useVisits(
  enabled: boolean,
  docs: Doc[],
  active: Doc | undefined,
  show: (docId: string) => void,
  openObject: (kind: string, name: string) => void,
) {
  const visits = useRef(noVisits);
  useEffect(() => {
    if (active) visits.current = visited(visits.current, visitOf(active));
  }, [active]);

  const go = useCallback(
    (by: -1 | 1) => {
      const next = stepped(visits.current, by, docs);
      const to = next?.list[next.at];
      if (!next || !to) return;
      visits.current = next;
      if (docs.some((d) => d.id === to.docId)) show(to.docId);
      else if (to.object) openObject(to.object.kind, to.object.name);
    },
    [docs, show, openObject],
  );

  const onKey = useEffectEvent((e: KeyboardEvent) => {
    if (!e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
    if ((mac && inText(e.target)) || document.querySelector('.modal-backdrop')) return;
    e.preventDefault();
    e.stopPropagation();
    go(e.key === 'ArrowLeft' ? -1 : 1);
  });
  const onMouse = useEffectEvent((e: MouseEvent) => {
    if (e.button !== 3 && e.button !== 4) return;
    e.preventDefault(); // the WebView would leave the page
    if (e.type === 'mouseup' && !document.querySelector('.modal-backdrop')) {
      go(e.button === 3 ? -1 : 1);
    }
  });
  useEffect(() => {
    if (!enabled) return;
    const key = (e: KeyboardEvent) => {
      onKey(e);
    };
    const mouse = (e: MouseEvent) => {
      onMouse(e);
    };
    window.addEventListener('keydown', key, true);
    window.addEventListener('mousedown', mouse, true);
    window.addEventListener('mouseup', mouse, true);
    return () => {
      window.removeEventListener('keydown', key, true);
      window.removeEventListener('mousedown', mouse, true);
      window.removeEventListener('mouseup', mouse, true);
    };
  }, [enabled]);

  return go;
}
