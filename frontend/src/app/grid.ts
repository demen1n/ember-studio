// AG Grid modules and theme are registered once and bundled locally.
import {
  AllCommunityModule,
  ModuleRegistry,
  themeQuartz,
  colorSchemeDark,
  colorSchemeLight,
  type Theme,
} from 'ag-grid-community';

import { useGridFont, useGridFontCss } from './fonts';
import { useTheme } from './theme';

ModuleRegistry.registerModules([AllCommunityModule]);

const schemes = { dark: colorSchemeDark, light: colorSchemeLight };
const cache = new Map<string, Theme>();

// gridTheme is a dense Quartz: rows a little taller than the text, small
// paddings, no rounded corners. Rows and header follow the font size.
function gridTheme(scheme: 'light' | 'dark', fontSize: number, fontFamily?: string): Theme {
  const id = `${scheme}:${String(fontSize)}:${fontFamily ?? ''}`;
  let t = cache.get(id);
  if (!t) {
    const rowHeight = Math.round(fontSize * 1.75);
    t = themeQuartz.withPart(schemes[scheme]).withParams({
      ...(fontFamily && { fontFamily }),
      fontSize,
      headerFontSize: fontSize,
      iconSize: Math.max(10, fontSize),
      rowHeight,
      headerHeight: rowHeight + 4,
      spacing: 4,
      cellHorizontalPaddingScale: 0.8,
      wrapperBorderRadius: 0,
      borderRadius: 2,
      columnBorder: true,
      headerColumnBorder: true,
    });
    cache.set(id, t);
  }
  return t;
}

export const useGridTheme = () => gridTheme(useTheme(), useGridFont().size, useGridFontCss());
