// The font size of data grids: one for all grids, kept in localStorage like
// panel sizes (a window setting, not a profile one).
import { useSyncExternalStore } from 'react';

export const gridFontMin = 9;
export const gridFontMax = 18;
export const gridFontDefault = 12;

const key = 'grid:font';
const listeners = new Set<() => void>();

function stored(): number {
  try {
    const v = Number(localStorage.getItem(key));
    return v >= gridFontMin && v <= gridFontMax ? v : gridFontDefault;
  } catch {
    return gridFontDefault;
  }
}

let size = stored();

export function setGridFont(n: number) {
  size = Math.min(gridFontMax, Math.max(gridFontMin, Math.round(n)));
  try {
    localStorage.setItem(key, String(size));
  } catch {
    // storage is unavailable: the size lasts until the window closes
  }
  listeners.forEach((f) => {
    f();
  });
}

const subscribe = (f: () => void) => {
  listeners.add(f);
  return () => {
    listeners.delete(f);
  };
};

export const useGridFont = () => useSyncExternalStore(subscribe, () => size);
