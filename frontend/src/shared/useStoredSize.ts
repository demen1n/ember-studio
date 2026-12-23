import { useScale } from '../app/scale';
import { getSettings, updateSettings, useSettings } from '../app/settings';

const clamp = (n: number, min: number, max: number) => Math.min(max, Math.max(min, n));

const set = (key: string, value: number) => {
  updateSettings({ panels: { ...getSettings().panels, [key]: value } });
};

// useStoredSize is a size in pixels kept between runs, within [min, max] at
// the scale of 100 %: it is stored for that scale and follows the real one.
export function useStoredSize(
  key: string,
  initial: number,
  min: number,
  max: number,
): [number, (n: number) => void] {
  const id = `size:${key}`;
  const stored = useSettings((s) => s.panels[id]);
  const scale = useScale();
  return [
    Math.round(clamp(stored ?? initial, min, max) * scale),
    (n: number) => {
      set(id, clamp(Math.round(n / scale), min, max));
    },
  ];
}

// useStoredFlag is an on/off setting kept between runs.
export function useStoredFlag(key: string, initial: boolean): [boolean, (v: boolean) => void] {
  const id = `flag:${key}`;
  const stored = useSettings((s) => s.panels[id]);
  return [
    stored === undefined ? initial : stored !== 0,
    (v: boolean) => {
      set(id, v ? 1 : 0);
    },
  ];
}
