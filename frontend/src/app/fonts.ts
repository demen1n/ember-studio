// The fonts of code and data grids. JetBrains Mono is bundled; any other
// font must be installed in the system, else a fallback is shown.
import '@fontsource/jetbrains-mono/400.css';
import '@fontsource/jetbrains-mono/700.css';
import * as monaco from 'monaco-editor/editor';

import {
  type CodeFont,
  codeFontSize,
  clampSize,
  getSettings,
  type GridFont,
  subscribeSettings,
  updateSettings,
  useSettings,
} from './settings';

export const bundledFont = 'JetBrains Mono';
const fallback = `"${bundledFont}", Consolas, Menlo, monospace`;

// familyCss makes a CSS font-family of what was typed: a name, or a list.
// What CSS does not take gives the fallback.
export function familyCss(family: string): string {
  const typed = family.trim();
  if (typed === '') return fallback;
  const css = `${/[,"']/.test(typed) ? typed : `"${typed}"`}, ${fallback}`;
  return CSS.supports('font-family', css) ? css : fallback;
}

const sample = 'mmmmmmmmmmlliWW@#';

function widthIn(font: string): number {
  const ctx = document.createElement('canvas').getContext('2d');
  if (!ctx) return 0;
  ctx.font = `72px ${font}`;
  return ctx.measureText(sample).width;
}

// isInstalled tells whether the system has a font: with it the text gets
// the same width whatever the fallback is.
export function isInstalled(name: string): boolean {
  if (name === bundledFont) return true;
  return (
    widthIn(`"${name}", monospace`) === widthIn(`"${name}", serif`) &&
    widthIn(`"${name}", serif`) === widthIn(`"${name}", sans-serif`)
  );
}

// Fonts to suggest: WebViews do not let a page list the installed ones
// without a permission, so the well-known names are tried.
const known = [
  'PragmataPro Mono Liga',
  'PragmataPro Liga',
  'PragmataPro Mono',
  'PragmataPro',
  'Cascadia Code',
  'Cascadia Mono',
  'Consolas',
  'Courier New',
  'DejaVu Sans Mono',
  'Fira Code',
  'Fira Mono',
  'Hack',
  'IBM Plex Mono',
  'Inconsolata',
  'Iosevka',
  'Liberation Mono',
  'Lucida Console',
  'Menlo',
  'Monaco',
  'Noto Sans Mono',
  'PT Mono',
  'Roboto Mono',
  'SF Mono',
  'Source Code Pro',
  'Ubuntu Mono',
];

export const installedFonts = () => [bundledFont, ...known.filter(isInstalled)];

export function setCodeFont(patch: Partial<CodeFont>) {
  const next = { ...getSettings().codeFont, ...patch };
  updateSettings({ codeFont: { ...next, size: clampSize(next.size, codeFontSize) } });
}

export function setGridFont(patch: Partial<GridFont>) {
  updateSettings({ gridFont: { ...getSettings().gridFont, ...patch } });
}

export const useCodeFont = () => useSettings((s) => s.codeFont);
export const useGridFont = () => useSettings((s) => s.gridFont);

// useCodeFontOptions are the font options of a Monaco editor.
export function useCodeFontOptions() {
  const f = useCodeFont();
  return { fontFamily: familyCss(f.family), fontSize: f.size, fontLigatures: f.ligatures };
}

// useGridFontCss is the family of data grids; undefined for the one of the
// interface.
export function useGridFontCss(): string | undefined {
  const { family } = useGridFont();
  const code = useCodeFont().family;
  if (family === '') return undefined;
  return familyCss(family === 'code' ? code : family);
}

// The CSS variable is for SQL texts outside of editors.
let applied = '';

function apply() {
  const css = familyCss(getSettings().codeFont.family);
  if (css === applied) return;
  applied = css;
  document.documentElement.style.setProperty('--mono', css);
  // Monaco may have measured the characters before the font was ready; the
  // cursor would be off the text then.
  void document.fonts.load(`14px ${css}`, 'aж').then(() => {
    monaco.editor.remeasureFonts();
  });
}

// initFonts waits for the bundled font, so that the first editor measures
// the right one.
export async function initFonts() {
  subscribeSettings(apply);
  apply();
  await Promise.all(
    ['14px', 'bold 14px'].map((f) => document.fonts.load(`${f} "${bundledFont}"`, 'aж')),
  ).catch(() => undefined);
}
