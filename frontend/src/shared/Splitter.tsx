import { startDrag } from './drag';

interface SplitterProps {
  size: number; // the size of the panel being resized
  onResize: (size: number) => void;
  // after: the panel is to the right of the splitter, so dragging left
  // makes it wider.
  after?: boolean;
  collapsed?: boolean;
  onToggle?: () => void; // double click hides or shows the panel
}

// Splitter is a vertical bar between two panels.
export function Splitter({
  size,
  onResize,
  after = false,
  collapsed = false,
  onToggle,
}: SplitterProps) {
  const hint = onToggle ? ', двойной щелчок — скрыть или показать' : '';
  return (
    <div
      className={`splitter${collapsed ? ' collapsed' : ''}`}
      title={
        collapsed ? 'Двойной щелчок — показать панель' : `Перетащите, чтобы изменить ширину${hint}`
      }
      onPointerDown={(e) => {
        if (collapsed || e.detail > 1) return;
        startDrag(e, (dx) => {
          onResize(after ? size - dx : size + dx);
        });
      }}
      onDoubleClick={onToggle}
    />
  );
}
