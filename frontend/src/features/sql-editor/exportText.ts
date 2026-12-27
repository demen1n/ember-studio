import type { api } from '../../wailsjs/go/models';

// ExportProgress follows internal/api/export.go.
export interface ExportProgress {
  connId: string;
  docId: string;
  rows: number;
}

const maxCell = '32 767'; // characters in a cell of XLSX

export function exporting(rows: number): string {
  return rows > 0 ? `Экспорт… строк: ${rows.toLocaleString('ru')}` : 'Экспорт…';
}

// exported tells how an export has ended.
export function exported(r: Omit<api.ExportResult, 'convertValues' | 'tx'>): string {
  if (r.error) return `Экспорт не выполнен: ${r.error}`;
  if (r.canceled) return r.rows > 0 ? 'Экспорт прерван, файл не записан' : '';
  const saved = `Сохранено строк: ${String(r.rows)} → ${r.path}`;
  if (r.shortened === 0) return saved;
  return `Обрезано значений: ${String(r.shortened)}, в ячейку XLSX входит не больше ${maxCell} символов. ${saved}`;
}
