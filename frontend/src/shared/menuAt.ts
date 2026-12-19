export interface MenuPlace {
  x: number;
  y: number;
  above?: number; // where the menu ends when there is no room below
}

// menuAt places a menu under the button that opens it, or above it: the menu
// never covers the button, so a second click hits no item.
export function menuAt(el: Element): MenuPlace {
  const r = el.getBoundingClientRect();
  return { x: r.left, y: r.bottom + 2, above: r.top - 2 };
}
