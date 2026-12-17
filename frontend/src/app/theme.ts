// The colour theme: chosen by the user or taken from the system. The CSS
// reads it from <html data-theme>, Monaco and AG Grid from useTheme.
import { useSyncExternalStore } from 'react';

import {
  getSettings,
  subscribeSettings,
  type ThemeChoice,
  updateSettings,
  useSettings,
} from './settings';

export type Theme = 'light' | 'dark';

const light = window.matchMedia('(prefers-color-scheme: light)');

function currentTheme(): Theme {
  const { theme } = getSettings();
  if (theme !== 'system') return theme;
  return light.matches ? 'light' : 'dark';
}

// applyTheme gives the theme to the CSS; main calls it before the first
// render.
export function applyTheme() {
  document.documentElement.dataset.theme = currentTheme();
}

subscribeSettings(applyTheme);
light.addEventListener('change', applyTheme);

const subscribe = (f: () => void) => {
  const unsubscribe = subscribeSettings(f);
  light.addEventListener('change', f);
  return () => {
    unsubscribe();
    light.removeEventListener('change', f);
  };
};

export const setThemeChoice = (theme: ThemeChoice) => {
  updateSettings({ theme });
};

export const useTheme = () => useSyncExternalStore(subscribe, currentTheme);
export const useThemeChoice = () => useSettings((s) => s.theme);

// useMonacoTheme names the Monaco theme (monaco/themes.ts) for the current one.
export const useMonacoTheme = () => (useTheme() === 'light' ? 'ember-light' : 'ember-dark');
