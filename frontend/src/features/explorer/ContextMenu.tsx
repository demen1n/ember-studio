import { useEffect } from 'react';

export interface MenuItem {
  label: string;
  onClick: () => void;
  disabled?: boolean;
}

interface ContextMenuProps {
  x: number;
  y: number;
  items: MenuItem[];
  onClose: () => void;
}

export function ContextMenu({ x, y, items, onClose }: ContextMenuProps) {
  useEffect(() => {
    const close = () => {
      onClose();
    };
    window.addEventListener('click', close);
    window.addEventListener('blur', close);
    return () => {
      window.removeEventListener('click', close);
      window.removeEventListener('blur', close);
    };
  }, [onClose]);

  return (
    <ul className="context-menu" style={{ left: x, top: y }} role="menu">
      {items.map((it) => (
        <li key={it.label} role="menuitem">
          <button type="button" disabled={it.disabled} onClick={it.onClick}>
            {it.label}
          </button>
        </li>
      ))}
    </ul>
  );
}
