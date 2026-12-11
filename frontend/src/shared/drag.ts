import type { PointerEvent as ReactPointerEvent } from 'react';

// startDrag follows the pointer until it is released and reports how far it
// moved from where the drag started.
export function startDrag(e: ReactPointerEvent, onMove: (dx: number, dy: number) => void) {
  e.preventDefault();
  e.stopPropagation();
  const x0 = e.clientX;
  const y0 = e.clientY;
  const move = (ev: PointerEvent) => {
    onMove(ev.clientX - x0, ev.clientY - y0);
  };
  const up = () => {
    window.removeEventListener('pointermove', move);
    window.removeEventListener('pointerup', up);
    document.body.classList.remove('dragging');
  };
  window.addEventListener('pointermove', move);
  window.addEventListener('pointerup', up);
  document.body.classList.add('dragging');
}
