// The scale of the interface, in percent. The CSS sizes are multiples of
// --px (styles/tokens.css); editors and grids have font sizes of their own.
// CSS zoom is no way: Monaco would take the mouse for another place.
import { getSettings, subscribeSettings, useSettings } from './settings';

export const scales = [90, 100, 110, 125, 150];

export const useScale = () => useSettings((s) => s.scale) / 100;

export function applyScale() {
  document.documentElement.style.setProperty('--px', `${String(getSettings().scale / 100)}px`);
}

subscribeSettings(applyScale);
