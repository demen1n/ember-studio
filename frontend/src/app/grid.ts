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

// The texts AG Grid shows by itself: overlays and the column filter of the
// monitoring lists. Keys are AG Grid's; a key left out stays in English.
export const gridLocale: Record<string, string> = {
  noRowsToShow: 'Нет строк',
  noMatchingRows: 'Нет строк по фильтру',
  loadingOoo: 'Загрузка…',
  exportingOoo: 'Выгрузка…',
  loadingError: 'Ошибка загрузки',

  applyFilter: 'Применить',
  clearFilter: 'Очистить',
  resetFilter: 'Сбросить',
  cancelFilter: 'Отмена',
  filterOoo: 'Фильтр…',
  empty: 'Выберите условие',
  equals: 'Равно',
  notEqual: 'Не равно',
  lessThan: 'Меньше',
  greaterThan: 'Больше',
  lessThanOrEqual: 'Меньше или равно',
  greaterThanOrEqual: 'Больше или равно',
  inRange: 'Между',
  inRangeStart: 'От',
  inRangeEnd: 'До',
  contains: 'Содержит',
  notContains: 'Не содержит',
  startsWith: 'Начинается с',
  endsWith: 'Заканчивается на',
  blank: 'Пусто',
  notBlank: 'Не пусто',
  before: 'До',
  after: 'После',
  andCondition: 'И',
  orCondition: 'ИЛИ',
  dateFormatOoo: 'дд.мм.гггг',
  textFilter: 'Текстовый фильтр',
  numberFilter: 'Числовой фильтр',
  dateFilter: 'Фильтр по дате',

  ariaLabelInputClear: 'Очистить',
  ariaFilterInput: 'Значение фильтра',
  ariaFilterValue: 'Значение фильтра',
  ariaFilteringOperator: 'Условие фильтра',
  ariaRowSelect: 'Выбрать строку',
  ariaSortableColumn: 'Нажмите Enter для сортировки',
};
