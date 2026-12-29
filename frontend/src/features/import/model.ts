import { importer } from '../../wailsjs/go/models';

export type Step = 'file' | 'map' | 'load';

export const stepTitles: Record<Step, string> = {
  file: '1. Файл',
  map: '2. Поля',
  load: '3. Загрузка',
};

// FileOpts is importer.FileOptions as a plain object; fixed-width bounds
// left out are guessed by the preview.
export type FileOpts = Omit<importer.FileOptions, 'bounds'> & { bounds?: number[] };

export const formats: [string, string][] = [
  ['csv', 'CSV / TSV'],
  ['fixed', 'TXT, фиксированная ширина'],
  ['xlsx', 'XLSX'],
  ['dbf', 'DBF'],
];

// FieldMap is importer.FieldMap as a plain object.
export type FieldMap = Omit<importer.FieldMap, never>;

export const encodings: [string, string][] = [
  ['auto', 'Определить'],
  ['UTF-8', 'UTF-8'],
  ['CP1251', 'Windows-1251'],
  ['CP866', 'DOS (866)'],
];

export const delimiters: [string, string][] = [
  [';', '; точка с запятой'],
  [',', ', запятая'],
  ['\\t', 'табуляция'],
  ['|', '| черта'],
];

// LoadOptions are the settings of the third step.
export interface LoadOptions {
  mode: 'insert' | 'merge';
  match: string[];
  batchSize: number;
  dryRun: boolean;
  continueOnError: boolean;
  emptyNull: boolean;
  dateOrder: 'DMY' | 'MDY';
  decimalComma: boolean;
  clear: boolean; // DELETE FROM the table before the rows
}

export const defaultOptions: LoadOptions = {
  mode: 'insert',
  match: [],
  batchSize: 1000,
  dryRun: false,
  continueOnError: true,
  emptyNull: true,
  dateOrder: 'DMY',
  decimalComma: true,
  clear: false,
};

export function buildJob(table: string, map: FieldMap[], o: LoadOptions, dryRun: boolean) {
  return importer.Job.createFrom({
    table,
    fields: [],
    map,
    mode: o.mode,
    match: o.mode === 'merge' ? o.match : [],
    batchSize: o.batchSize,
    dryRun,
    continueOnError: o.continueOnError,
    emptyNull: o.emptyNull,
    clear: o.clear,
    format: { dateOrder: o.dateOrder, decimalComma: o.decimalComma },
  });
}

// mapWarnings lists the problems of a mapping the server would refuse.
export function mapWarnings(fields: importer.Field[], map: FieldMap[]): string[] {
  const out: string[] = [];
  const bySource = new Map(map.map((m) => [m.field, m]));
  for (const f of fields) {
    const m = bySource.get(f.name);
    const skipped = !m || m.source === 'skip';
    if (skipped && f.notNull && !f.generated && !f.triggered) {
      out.push(`${f.name}: NOT NULL без значения и без умолчания`);
    }
    if (m?.source === 'generator' && m.generator === '') {
      out.push(`${f.name}: не выбран генератор`);
    }
  }
  if (map.every((m) => m.source === 'skip')) out.push('не выбрано ни одного поля');
  return out;
}

// mapHints lists what the user should know of a mapping that may still load:
// whether a trigger fills the field, only the server can tell.
export function mapHints(fields: importer.Field[], map: FieldMap[]): string[] {
  const used = new Set(map.filter((m) => m.source !== 'skip').map((m) => m.field));
  return fields
    .filter((f) => f.notNull && !f.generated && f.triggered && !used.has(f.name))
    .map((f) => `${f.name}: NOT NULL без значения, его должен подставить триггер BEFORE INSERT`);
}

export function formatMs(ms: number): string {
  return ms < 1000 ? `${String(Math.round(ms))} мс` : `${(ms / 1000).toFixed(1)} с`;
}
