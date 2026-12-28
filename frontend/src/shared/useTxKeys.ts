import { type RefObject, useEffect } from 'react';

import { type TxKey, txKey } from './txKeys';
import { isModalOpen } from './modals';

// useTxKeys handles Ctrl+Alt+C and Ctrl+Alt+R wherever the focus is, while
// root is shown: in the text, the result, the tree or nowhere. An open
// dialog keeps them.
export function useTxKeys(
  root: RefObject<HTMLElement | null>,
  enabled: boolean,
  onKey: (k: TxKey) => void,
) {
  useEffect(() => {
    if (!enabled) return;
    const onKeyDown = (e: KeyboardEvent) => {
      const k = txKey(e);
      if (!k) return;
      const el = root.current;
      if (!el || el.offsetParent === null) return; // another tab is shown
      if (isModalOpen()) return;
      e.preventDefault();
      onKey(k);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [root, enabled, onKey]);
}
