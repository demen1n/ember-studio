import { useEffect, useLayoutEffect, useRef, useState } from 'react';

import type { MenuPlace } from './menuAt';

export interface MenuItem {
  label: string;
  onClick: () => void;
  disabled?: boolean;
  hint?: string; // a shortcut, at the right
  danger?: boolean;
  divider?: boolean; // a line above the item
}

interface ContextMenuProps extends MenuPlace {
  items: MenuItem[];
  onClose: () => void;
}

// ContextMenu closes on a choice, Escape and a press outside of it. It moves
// to stay inside the window.
export function ContextMenu({ x, y, above, items, onClose }: ContextMenuProps) {
  const root = useRef<HTMLUListElement>(null);
  const [pos, setPos] = useState({ x, y });

  useLayoutEffect(() => {
    const r = root.current?.getBoundingClientRect();
    if (!r) return;
    const fits = y + r.height <= window.innerHeight - 4;
    const top = fits || above === undefined ? y : above - r.height;
    setPos({
      x: Math.max(4, Math.min(x, window.innerWidth - r.width - 4)),
      y: Math.max(4, Math.min(top, window.innerHeight - r.height - 4)),
    });
  }, [x, y, above, items.length]);

  useEffect(() => {
    const outside = (e: PointerEvent) => {
      if (!root.current?.contains(e.target as Node)) onClose();
    };
    const key = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      e.stopPropagation();
      onClose();
    };
    window.addEventListener('pointerdown', outside, true);
    window.addEventListener('keydown', key, true);
    window.addEventListener('blur', onClose);
    return () => {
      window.removeEventListener('pointerdown', outside, true);
      window.removeEventListener('keydown', key, true);
      window.removeEventListener('blur', onClose);
    };
  }, [onClose]);

  return (
    <ul ref={root} className="context-menu" style={{ left: pos.x, top: pos.y }} role="menu">
      {items.map((it) => (
        <li key={it.label} role="menuitem" className={it.divider ? 'divider' : undefined}>
          <button
            type="button"
            className={it.danger ? 'menu-danger' : undefined}
            disabled={it.disabled}
            onClick={() => {
              onClose();
              it.onClick();
            }}
          >
            <span>{it.label}</span>
            {it.hint && <kbd>{it.hint}</kbd>}
          </button>
        </li>
      ))}
    </ul>
  );
}
