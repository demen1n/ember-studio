// Monaco themes of the app. Monaco takes only hex, so the surfaces repeat
// the tokens of app/styles/tokens.css: keep both in step.
import * as monaco from 'monaco-editor/editor';

interface Palette {
  bg: string;
  text: string;
  muted: string;
  raised: string;
  border: string;
  line: string;
  selection: string;
  selectionOff: string;
  guide: string;
  cursor: string;
  focus: string;
  listActive: string;
  keyword: string;
  type: string;
  fn: string;
  string: string;
  number: string;
  variable: string;
  comment: string;
  operator: string;
  added: string;
  removed: string;
  error: string;
  warning: string;
}

const dark: Palette = {
  bg: '#1d2129',
  text: '#dbe0e8',
  muted: '#7f8a9b',
  raised: '#272d37',
  border: '#3b4451',
  line: '#232831',
  selection: '#2f4361',
  selectionOff: '#2b3647',
  guide: '#2b313b',
  cursor: '#f2803f',
  focus: '#6f9fd8',
  listActive: '#293a52',
  keyword: '#8ab4f8',
  type: '#6fc7c1',
  fn: '#c3a6ee',
  string: '#a3cf8f',
  number: '#e2b78c',
  variable: '#e3a3c4',
  comment: '#8490a1',
  operator: '#a9b4c3',
  added: '#7cc79a26',
  removed: '#ff8f9a26',
  error: '#ff8f9a',
  warning: '#e6c455',
};

const light: Palette = {
  bg: '#ffffff',
  text: '#1b2029',
  muted: '#6b7585',
  raised: '#ffffff',
  border: '#c3cad4',
  line: '#f4f6f9',
  selection: '#cde0f7',
  selectionOff: '#dfe8f3',
  guide: '#e4e8ed',
  cursor: '#d4550c',
  focus: '#2c6cb8',
  listActive: '#d9e6f6',
  keyword: '#1d55b0',
  type: '#0b6f6b',
  fn: '#7440b0',
  string: '#2f7030',
  number: '#8f4c12',
  variable: '#a02a6b',
  comment: '#667080',
  operator: '#4c5666',
  added: '#1e7a4a1f',
  removed: '#c41f3e1a',
  error: '#b81e3a',
  warning: '#8a6500',
};

function define(name: string, base: 'vs' | 'vs-dark', p: Palette) {
  const c = (token: string, color: string, fontStyle?: string) => ({
    token,
    foreground: color.slice(1),
    ...(fontStyle && { fontStyle }),
  });
  monaco.editor.defineTheme(name, {
    base,
    inherit: true,
    // The ".sql" ones override the rules Monaco has for its own T-SQL: red
    // strings and magenta functions come from there.
    rules: [
      c('', p.text),
      c('keyword', p.keyword),
      c('type', p.type),
      c('predefined', p.fn),
      c('predefined.sql', p.fn),
      c('string', p.string),
      c('string.sql', p.string),
      c('number', p.number),
      c('variable', p.variable),
      c('comment', p.comment),
      c('operator', p.operator),
      c('operator.sql', p.operator),
      c('delimiter', p.operator),
    ],
    colors: {
      foreground: p.text,
      focusBorder: p.focus,
      'editor.background': p.bg,
      'editor.foreground': p.text,
      'editorLineNumber.foreground': p.muted,
      'editorLineNumber.activeForeground': p.text,
      'editor.lineHighlightBackground': p.line,
      'editor.lineHighlightBorder': '#00000000',
      'editor.selectionBackground': p.selection,
      'editor.inactiveSelectionBackground': p.selectionOff,
      'editorCursor.foreground': p.cursor,
      'editorBracketHighlight.foreground1': p.operator,
      'editorBracketHighlight.foreground2': p.type,
      'editorBracketHighlight.foreground3': p.fn,
      'editorIndentGuide.background1': p.guide,
      'editorIndentGuide.activeBackground1': p.border,
      'editorOverviewRuler.border': '#00000000',
      'editorError.foreground': p.error,
      'editorWarning.foreground': p.warning,
      'editorWidget.background': p.raised,
      'editorWidget.border': p.border,
      'editorSuggestWidget.background': p.raised,
      'editorSuggestWidget.border': p.border,
      'editorSuggestWidget.selectedBackground': p.listActive,
      'editorSuggestWidget.selectedForeground': p.text,
      'editorSuggestWidget.highlightForeground': p.focus,
      'editorSuggestWidget.focusHighlightForeground': p.focus,
      'editorHoverWidget.background': p.raised,
      'editorHoverWidget.border': p.border,
      'menu.background': p.raised,
      'menu.foreground': p.text,
      'menu.selectionBackground': p.listActive,
      'menu.selectionForeground': p.text,
      'menu.border': p.border,
      'list.hoverBackground': p.line,
      'scrollbarSlider.background': `${p.muted}40`,
      'scrollbarSlider.hoverBackground': `${p.muted}70`,
      'scrollbarSlider.activeBackground': `${p.muted}90`,
      'scrollbar.shadow': '#00000000',
      'diffEditor.insertedTextBackground': p.added,
      'diffEditor.removedTextBackground': p.removed,
      'diffEditor.insertedLineBackground': p.added,
      'diffEditor.removedLineBackground': p.removed,
    },
  });
}

export function defineThemes() {
  define('ember-dark', 'vs-dark', dark);
  define('ember-light', 'vs', light);
}
