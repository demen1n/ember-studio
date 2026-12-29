// The settings of the program: theme, fonts, panel sizes. They are kept in
// settings.json next to the profiles and read once, before the first render.
import { useSyncExternalStore } from 'react';

import { asDateFormat, type DateFormat } from '../features/results/dates';
import { asDecimalMark, type DecimalMark } from '../features/results/numbers';
import type { Snippet } from '../features/snippets/model';
import { report } from '../shared/report';
import { SaveSettings, Settings } from '../wailsjs/go/api/App';
import { config } from '../wailsjs/go/models';

export type ThemeChoice = 'system' | 'light' | 'dark';

export interface CodeFont {
  family: string; // '' for the bundled font
  size: number;
  ligatures: boolean;
}

export interface GridFont {
  family: string; // '' as the interface, 'code' as the code
  size: number;
}

// TriggerView is how a trigger is edited: as one statement, or its header in
// a form apart from the body.
export type TriggerView = 'text' | 'form';

// Favorite is an object kept at hand in the database of a profile.
export interface Favorite {
  profile: string; // ID
  kind: string;
  name: string;
}

export interface AppSettings {
  theme: ThemeChoice;
  scale: number; // of the interface, percent
  codeFont: CodeFont;
  gridFont: GridFont;
  dateFormat: DateFormat; // grids, the clipboard and export
  decimalMark: DecimalMark; // of numbers copied as a table
  triggerView: TriggerView;
  endIdleTx: boolean; // roll back transactions without changes when unused
  panels: Record<string, number>;
  favorites: Favorite[];
  snippets: Snippet[];
  backupsOff: boolean; // no daily copies of the local data
  backupDir: string; // of the copies; empty for the default folder
}

export const codeFontSize = { min: 8, max: 40, initial: 14 };
export const gridFontSize = { min: 9, max: 18, initial: 12 };

export const interfaceScale = { min: 90, max: 150, initial: 100 };

export const defaultFonts: Pick<AppSettings, 'codeFont' | 'gridFont'> = {
  codeFont: { family: '', size: codeFontSize.initial, ligatures: false },
  gridFont: { family: '', size: gridFontSize.initial },
};

let current: AppSettings = {
  theme: 'system',
  scale: interfaceScale.initial,
  ...defaultFonts,
  dateFormat: 'dmy',
  decimalMark: 'comma',
  triggerView: 'text',
  endIdleTx: false,
  panels: {},
  favorites: [],
  snippets: [],
  backupsOff: false,
  backupDir: '',
};
const listeners = new Set<() => void>();

export const getSettings = () => current;

export const subscribeSettings = (f: () => void) => {
  listeners.add(f);
  return () => {
    listeners.delete(f);
  };
};

// useSettings returns a part of the settings; pick must return the same
// object until that part changes.
export const useSettings = <T>(pick: (s: AppSettings) => T) =>
  useSyncExternalStore(subscribeSettings, () => pick(current));

export const useDateFormat = () => useSettings((s) => s.dateFormat);

// Dragging a splitter or the wheel changes a setting many times a second:
// the file is written a moment after the last change.
const saveDelay = 400;
let timer = 0;

function save() {
  window.clearTimeout(timer);
  timer = 0;
  return SaveSettings(config.Settings.createFrom(current)).catch((e: unknown) => {
    report('save settings', e);
  });
}

export function updateSettings(patch: Partial<AppSettings>) {
  current = { ...current, ...patch };
  listeners.forEach((f) => {
    f();
  });
  window.clearTimeout(timer);
  timer = window.setTimeout(() => void save(), saveDelay);
}

// flushSettings writes a change that still waits for its moment.
export const flushSettings = () => (timer ? save() : Promise.resolve());

window.addEventListener('pagehide', () => void flushSettings());

export const clampSize = (n: number, { min, max }: { min: number; max: number }) =>
  Math.min(max, Math.max(min, Math.round(n)));

const sizeOr = (n: number, range: typeof codeFontSize) =>
  n > 0 ? clampSize(n, range) : range.initial;

const asTheme = (v: string | null): ThemeChoice => (v === 'light' || v === 'dark' ? v : 'system');

// initSettings reads the settings; without them the defaults stay.
export async function initSettings() {
  try {
    const s = await Settings();
    const old = legacy();
    current = {
      theme: asTheme(s.theme || old.theme),
      scale: sizeOr(s.scale, interfaceScale),
      codeFont: {
        family: s.codeFont.family,
        size: sizeOr(s.codeFont.size, codeFontSize),
        ligatures: s.codeFont.ligatures,
      },
      gridFont: {
        family: s.gridFont.family,
        size: sizeOr(s.gridFont.size || old.gridSize, gridFontSize),
      },
      dateFormat: asDateFormat(s.dateFormat),
      decimalMark: asDecimalMark(s.decimalMark),
      endIdleTx: s.endIdleTx,
      triggerView: s.triggerView === 'form' ? 'form' : 'text',
      panels: { ...old.panels, ...s.panels },
      favorites: s.favorites,
      snippets: s.snippets,
      backupsOff: s.backupsOff,
      backupDir: s.backupDir,
    };
    if (old.keys.length === 0) return;
    await SaveSettings(config.Settings.createFrom(current));
    old.keys.forEach((k) => {
      localStorage.removeItem(k);
    });
  } catch (e) {
    report('settings', e);
  }
}

// legacy collects what earlier versions kept in the localStorage of the
// WebView; it moves to the file at the first start.
function legacy() {
  const out = {
    theme: '',
    gridSize: 0,
    panels: {} as Record<string, number>,
    keys: [] as string[],
  };
  for (const key of Object.keys(localStorage)) {
    const value = localStorage.getItem(key) ?? '';
    if (key === 'theme') out.theme = value;
    else if (key === 'grid:font') out.gridSize = Number(value) || 0;
    else if (/^(size|flag):/.test(key)) out.panels[key] = Math.round(Number(value)) || 0;
    else continue;
    out.keys.push(key);
  }
  return out;
}
