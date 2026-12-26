// Numeric columns are right-aligned and shown with thousands separators.
// Only the display changes: editing, export and copying use the raw value.

const numericTypes = new Set([
  'SHORT',
  'LONG',
  'INT64',
  'INT128',
  'FLOAT',
  'DOUBLE',
  'D_FLOAT',
  'DECFLOAT(16)',
  'DECFLOAT(34)',
  'DECFIXED',
]);

// isNumericType reports whether a driver column type holds numbers.
export function isNumericType(t: string): boolean {
  return numericTypes.has(t);
}

const plain = /^(-?)(\d+)(\.\d+)?$/;
const sep = ' '; // narrow no-break space

// groupThousands separates thousands in the integer part of a plain decimal
// ("-1234567.50" → "-1 234 567.50"). Anything else (exponents, NaN) is
// returned as is.
export function groupThousands(v: number | string): string {
  const s = String(v);
  const m = plain.exec(s);
  if (!m) return s;
  const [, sign = '', int = '', frac = ''] = m;
  return sign + int.replace(/\B(?=(\d{3})+(?!\d))/g, sep) + frac;
}

// rowsText is a number of rows for the interface.
export const rowsText = (n: number) => n.toLocaleString('ru-RU');

// DecimalMark separates the fraction in numbers copied as a table.
export type DecimalMark = 'comma' | 'point';

export const asDecimalMark = (v: string | undefined): DecimalMark =>
  v === 'point' ? 'point' : 'comma';
