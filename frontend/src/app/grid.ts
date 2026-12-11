// AG Grid modules and theme are registered once and bundled locally.
import {
  AllCommunityModule,
  ModuleRegistry,
  themeQuartz,
  colorSchemeDark,
  colorSchemeLight,
} from 'ag-grid-community';

import { useTheme } from './theme';

ModuleRegistry.registerModules([AllCommunityModule]);

const dark = themeQuartz.withPart(colorSchemeDark);
const light = themeQuartz.withPart(colorSchemeLight);

export const useGridTheme = () => (useTheme() === 'light' ? light : dark);
