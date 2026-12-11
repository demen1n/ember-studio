// The colour theme: chosen by the user or taken from the system. The CSS
// reads it from <html data-theme>, Monaco and AG Grid from useTheme.
import { useSyncExternalStore } from 'react';

export type ThemeChoice = 'system' | 'light' | 'dark';
export type Theme = 'light' | 'dark';

const key = 'theme';
const light = window.matchMedia('(prefers-color-scheme: light)');
const listeners = new Set<() => void>();

function stored(): ThemeChoice {
  try {
    const v = localStorage.getItem(key);
    return v === 'light' || v === 'dark' ? v : 'system';
  } catch {
    return 'system';
  }
}

let choice = stored();
let theme = resolve();

function resolve(): Theme {
  if (choice !== 'system') return choice;
  return light.matches ? 'light' : 'dark';
}

function update() {
  theme = resolve();
  document.documentElement.dataset.theme = theme;
  listeners.forEach((f) => {
    f();
  });
}

light.addEventListener('change', update);
document.documentElement.dataset.theme = theme;

export function setThemeChoice(c: ThemeChoice) {
  choice = c;
  try {
    localStorage.setItem(key, c);
  } catch {
    // storage is unavailable: the choice lasts until the window closes
  }
  update();
}

const subscribe = (f: () => void) => {
  listeners.add(f);
  return () => {
    listeners.delete(f);
  };
};

export const useTheme = () => useSyncExternalStore(subscribe, () => theme);
export const useThemeChoice = () => useSyncExternalStore(subscribe, () => choice);

// useMonacoTheme names the built-in Monaco theme for the current one.
export const useMonacoTheme = () => (useTheme() === 'light' ? 'vs' : 'vs-dark');
