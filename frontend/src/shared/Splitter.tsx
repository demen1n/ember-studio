import { startDrag } from './drag';

interface SplitterProps {
  size: number; // the size of the panel being resized
  onResize: (size: number) => void;
  // after: the panel is to the right of the splitter, so dragging left
  // makes it wider.
  after?: boolean;
  horizontal?: boolean; // the panels are one above the other
  collapsed?: boolean;
  onToggle?: () => void; // double click hides or shows the panel
}

// Splitter is a bar between two panels, vertical unless horizontal is set.
export function Splitter({
  size,
  onResize,
  after = false,
  horizontal = false,
  collapsed = false,
  onToggle,
}: SplitterProps) {
  const hint = onToggle ? ', двойной щелчок — скрыть или показать' : '';
  return (
    <div
      className={`splitter${collapsed ? ' collapsed' : ''}${horizontal ? ' horizontal' : ''}`}
      title={
        collapsed
          ? 'Двойной щелчок — показать панель'
          : `Перетащите, чтобы изменить ${horizontal ? 'высоту' : 'ширину'}${hint}`
      }
      onPointerDown={(e) => {
        if (collapsed || e.detail > 1) return;
        startDrag(e, (dx, dy) => {
          const d = horizontal ? dy : dx;
          onResize(after ? size - d : size + d);
        });
      }}
      onDoubleClick={onToggle}
    />
  );
}
