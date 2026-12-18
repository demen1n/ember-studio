// Dates in grids. Values stay as the server gives them, yyyy-mm-dd: their
// text sorts as the dates do, and totals and filters rely on that. Only
// what people see, copy and type is in the date format of the settings.
import type { ColDef, ValueFormatterParams, ValueParserParams } from 'ag-grid-community';

export type DateFormat = 'dmy' | 'iso';

export const asDateFormat = (v: string | undefined): DateFormat => (v === 'iso' ? 'iso' : 'dmy');

// hasDate tells column types whose values start with a date: DATE,
// TIMESTAMP and TIMESTAMP WITH TIMEZONE.
export const hasDate = (type: string) => type.startsWith('DATE') || type.startsWith('TIMESTAMP');

const iso = /^(\d{4})-(\d{2})-(\d{2})/;
const dmy = /^\s*(\d{1,2})\.(\d{1,2})\.(\d{4})/;

// showDate puts the date at the start of v in the format f; other text
// stays as it is.
export function showDate(v: string, f: DateFormat): string {
  if (f === 'iso') return v;
  return v.replace(iso, (_, y: string, m: string, d: string) => `${d}.${m}.${y}`);
}

// readDate turns a typed dd.mm.yyyy at the start of v back into yyyy-mm-dd;
// other text goes to the server as it is.
export function readDate(v: string): string {
  return v.replace(
    dmy,
    (_, d: string, m: string, y: string) => `${y}-${m.padStart(2, '0')}-${d.padStart(2, '0')}`,
  );
}

// dateColumn is what a grid column of type needs to show, copy and edit
// dates in the format f; nothing for other types.
export function dateColumn<T>(type: string, f: DateFormat): Partial<ColDef<T>> {
  if (!hasDate(type)) return {};
  return {
    valueFormatter: (p: ValueFormatterParams<T>) =>
      typeof p.value === 'string' ? showDate(p.value, f) : '',
    valueParser: (p: ValueParserParams<T>) =>
      typeof p.newValue === 'string' ? readDate(p.newValue) : (p.newValue as unknown),
    cellEditorParams: { useFormatter: true },
  };
}
