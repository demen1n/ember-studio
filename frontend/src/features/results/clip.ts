// Cells as a table for the clipboard: tab-separated text for editors, and
// HTML for spreadsheets, which tells text from numbers.
import type { Row } from './blob';
import { isBlobRef, isFileRef } from './blob';
import { type DateFormat, hasDate, showDate } from './dates';
import { type DecimalMark, isNumericType } from './numbers';

export interface ClipColumn {
  name: string;
  type: string;
  index: number; // in a row
}

export interface ClipOptions {
  header: boolean;
  dates: DateFormat;
  decimal: DecimalMark;
}

export interface Clip {
  text: string;
  html: string; // '' when the table is too large for it
  blobs: number; // cells whose value is not here, only its size
}

// Building and pasting HTML of more cells takes too long.
const maxHtmlCells = 300_000;
// A spreadsheet keeps 15 digits of a number and makes the rest zeros.
const maxDigits = 15;

const zeroFraction = /(\d{2}:\d{2}:\d{2})\.0+(?=\s|$)/;

function plain(v: unknown): string {
  if (typeof v === 'string') return v;
  if (typeof v === 'number' || typeof v === 'boolean') return String(v);
  return '';
}

// cellText is a value in a table; NULL is an empty cell. A time loses a
// fraction of zeros: with it a spreadsheet sees no time.
export function cellText(v: unknown, type: string, o: Omit<ClipOptions, 'header'>): string {
  if (isFileRef(v)) return `[файл ${v.name}]`;
  if (isBlobRef(v)) return `[BLOB, байт: ${String(v.size)}]`;
  const s = plain(v);
  if (isNumericType(type)) return o.decimal === 'comma' ? s.replace('.', ',') : s;
  if (hasDate(type)) return showDate(s, o.dates).replace(zeroFraction, '$1');
  return type.startsWith('TIME') ? s.replace(zeroFraction, '$1') : s;
}

// isText tells what a spreadsheet must not read as a number, date or formula.
function isText(s: string, type: string): boolean {
  if (isNumericType(type)) return s.replace(/e.*$/i, '').replace(/\D/g, '').length > maxDigits;
  return !hasDate(type) && !type.startsWith('TIME') && type !== 'BOOLEAN';
}

const quoted = (s: string) => (/["\t\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s);

const entities: Partial<Record<string, string>> = { '&': '&amp;', '<': '&lt;', '>': '&gt;' };
const escaped = (s: string) =>
  s
    .replace(/[&<>]/g, (c) => entities[c] ?? c)
    .replace(/\r\n|\r|\n/g, '<br style="mso-data-placement:same-cell">');

const textCell = `<td style="mso-number-format:'\\@';white-space:pre-wrap">`;

export function toClip(columns: ClipColumn[], rows: Row[], o: ClipOptions): Clip {
  const withHtml = columns.length * rows.length <= maxHtmlCells;
  const lines: string[] = [];
  const trs: string[] = [];
  let blobs = 0;
  if (o.header) {
    lines.push(columns.map((c) => quoted(c.name)).join('\t'));
    trs.push(`<tr>${columns.map((c) => `${textCell}${escaped(c.name)}</td>`).join('')}</tr>`);
  }
  for (const row of rows) {
    const cells = columns.map((c) => {
      const v = row[c.index];
      if (isBlobRef(v)) blobs++;
      return cellText(v, c.type, o);
    });
    lines.push(cells.map(quoted).join('\t'));
    if (!withHtml) continue;
    const tds = columns.map((c, i) => {
      const s = cells[i] ?? '';
      return `${s !== '' && isText(s, c.type) ? textCell : '<td>'}${escaped(s)}</td>`;
    });
    trs.push(`<tr>${tds.join('')}</tr>`);
  }
  return {
    text: lines.join('\r\n'),
    html: withHtml ? `<table>${trs.join('')}</table>` : '',
    blobs,
  };
}
