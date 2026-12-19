// AG Grid modules and theme are registered once and bundled locally.
import { AllCommunityModule, ModuleRegistry, themeQuartz, type Theme } from 'ag-grid-community';

import { useGridFont, useGridFontCss } from './fonts';

ModuleRegistry.registerModules([AllCommunityModule]);

const cache = new Map<string, Theme>();

// gridTheme is a dense Quartz: rows a little taller than the text, small
// paddings, no rounded corners. Rows and header follow the font size. The
// colours are the CSS tokens, so both colour themes share one grid theme.
function gridTheme(fontSize: number, fontFamily?: string): Theme {
  const id = `${String(fontSize)}:${fontFamily ?? ''}`;
  let t = cache.get(id);
  if (!t) {
    const rowHeight = Math.round(fontSize * 1.75);
    t = themeQuartz.withParams({
      fontFamily: fontFamily ?? 'inherit',
      fontSize,
      headerFontSize: fontSize,
      headerFontWeight: 600,
      iconSize: Math.max(10, fontSize),
      rowHeight,
      headerHeight: rowHeight + 4,
      spacing: 4,
      cellHorizontalPaddingScale: 0.8,
      wrapperBorder: false,
      wrapperBorderRadius: 0,
      borderRadius: 4,
      browserColorScheme: 'inherit',
      accentColor: 'var(--focus)',
      backgroundColor: 'var(--bg)',
      chromeBackgroundColor: 'var(--panel)',
      foregroundColor: 'var(--text)',
      textColor: 'var(--text)',
      borderColor: 'var(--border)',
      headerBackgroundColor: 'var(--panel)',
      headerTextColor: 'var(--muted)',
      rowHoverColor: 'var(--hover)',
      selectedRowBackgroundColor: 'var(--selected)',
      rowBorder: { color: 'var(--row-border)' },
      columnBorder: { color: 'var(--row-border)' },
      headerColumnBorder: { color: 'var(--border)' },
      headerColumnResizeHandleColor: 'transparent',
      menuBackgroundColor: 'var(--raised)',
    });
    cache.set(id, t);
  }
  return t;
}

export const useGridTheme = () => gridTheme(useGridFont().size, useGridFontCss());
