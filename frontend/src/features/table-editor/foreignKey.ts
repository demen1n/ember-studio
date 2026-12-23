// The choices of the foreign key dialog: tables a column may refer to, the
// keys of a table, and whether the types fit.
import { score } from '../palette/rank';
import type { Column, ForeignKey, Key, Table, TypeSpec } from './model';

// Words of a column name that say it is a reference, not to what.
const refWords = new Set(['ID', 'FK', 'CODE', 'NUM', 'NO', 'REF', 'KEY']);

// guess tells how well a table fits a column by name, the less the better:
// CUSTOMER_ID is probably of CUSTOMER, CUSTOMERS or REF_CUSTOMER.
function guess(column: string, table: string): number | undefined {
  const words = column.toUpperCase().split('_');
  while (words.length > 1 && refWords.has(words.at(-1) ?? '')) words.pop();
  while (words.length > 1 && refWords.has(words[0] ?? '')) words.shift();
  const stem = words.join('_');
  const t = table.toUpperCase();
  if (stem.length < 2 || refWords.has(stem)) return undefined;
  if (t === stem) return 0;
  if (t === `${stem}S` || t === `${stem}ES`) return 1;
  if (stem.endsWith(`_${t}`)) return 2;
  if (t.endsWith(`_${stem}`) || t.endsWith(`_${stem}S`)) return 3;
  if (t.startsWith(`${stem}_`)) return 4;
  return undefined;
}

// findTables lists the tables that fit what is typed; with nothing typed,
// those that fit the column by name come first.
export function findTables(tables: string[], query: string, column: string, max = 50): string[] {
  const q = query.trim().toLowerCase();
  const rated = tables.map((t) => ({ t, s: q === '' ? (guess(column, t) ?? 9) : score(t, q) }));
  return rated
    .filter((r): r is { t: string; s: number } => r.s !== undefined)
    .sort((a, b) => a.s - b.s || (q === '' ? 0 : a.t.length - b.t.length))
    .slice(0, max)
    .map((r) => r.t);
}

export interface TargetKey {
  title: string;
  columns: string[];
}

// targetKeys are the keys a foreign key may refer to, the primary first.
export function targetKeys(t: Table): TargetKey[] {
  const key = (kind: string, k: Key): TargetKey => {
    const columns = k.columns ?? [];
    return { title: `${columns.join(', ')} — ${kind}`, columns };
  };
  return [
    ...(t.primaryKey ? [key('PRIMARY KEY', t.primaryKey)] : []),
    ...(t.uniques ?? []).map((k) => key('UNIQUE', k)),
  ];
}

// pairColumns picks a column of the table for each column of the key: the
// one the key is made for, and columns of the same name; '' is to choose.
export function pairColumns(column: string, own: string[], key: string[]): string[] {
  const same = key.indexOf(column);
  const alike = key.findIndex((k) => column.endsWith(`_${k}`));
  const at = same >= 0 ? same : Math.max(alike, 0);
  return key.map((k, i) => (i === at ? column : k !== column && own.includes(k) ? k : ''));
}

// typeGroup names the kind of index keys a type has: Firebird takes a
// foreign key only between columns of the same one (checked on 5.0).
export function typeGroup(t: TypeSpec, charset: string): string {
  switch (t.name) {
    case 'SMALLINT':
    case 'INTEGER':
    case 'FLOAT':
    case 'DOUBLE PRECISION':
      return 'number';
    case 'NUMERIC':
    case 'DECIMAL':
      return t.precision <= 9 ? 'number' : t.precision <= 18 ? 'BIGINT' : 'INT128';
    case 'CHAR':
    case 'VARCHAR':
      return `text ${t.charset || charset}`;
    case 'BINARY':
    case 'VARBINARY':
      return 'text OCTETS';
    default:
      return t.name; // BIGINT, INT128, DECFLOAT, dates and times, BOOLEAN
  }
}

// fits tells whether a column may refer to another. The collation of a
// domain is not known here: only declared ones are compared.
export function fits(a: Column, b: Column, charset: string): boolean {
  if (typeGroup(a.type, charset) !== typeGroup(b.type, charset)) return false;
  return !!a.domain || !!b.domain || a.collation === b.collation;
}

// keysWith are the foreign keys that have a column.
export const keysWith = (t: Table, column: string): ForeignKey[] =>
  (t.foreignKeys ?? []).filter((k) => k.columns?.includes(column));
