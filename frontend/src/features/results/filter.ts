// Conditions on the columns of a result, checked on the client the way the
// server would.
import type { Row } from './blob';
import { compareDecimal } from './decimal';
import { isNumericType } from './numbers';

export type Kind = 'number' | 'date' | 'time' | 'timestamp' | 'text' | 'boolean' | 'other';

export type Op =
  | 'eq'
  | 'ne'
  | 'gt'
  | 'ge'
  | 'lt'
  | 'le'
  | 'contains'
  | 'starts'
  | 'true'
  | 'false'
  | 'null'
  | 'notNull';

// Condition is a row of the filter panel. or joins it to the one before;
// AND binds stronger, as in SQL.
export interface Condition {
  id: number;
  or: boolean;
  col: number;
  op: Op;
  value: string; // as typed
}

const kinds: Partial<Record<string, Kind>> = {
  DATE: 'date',
  TIME: 'time',
  TIMESTAMP: 'timestamp',
  TEXT: 'text',
  VARYING: 'text',
  BOOLEAN: 'boolean',
};

// kindOf: long BLOBs stay on the Go side and times with a zone do not
// compare as text, so these can only be NULL or not.
export const kindOf = (type: string): Kind =>
  isNumericType(type) ? 'number' : (kinds[type] ?? 'other');

const order: Op[] = ['eq', 'ne', 'gt', 'ge', 'lt', 'le'];
const nulls: Op[] = ['null', 'notNull'];

export function opsOf(kind: Kind): Op[] {
  switch (kind) {
    case 'text':
      return ['contains', 'starts', 'eq', 'ne', ...nulls];
    case 'boolean':
      return ['true', 'false', ...nulls];
    case 'other':
      return nulls;
    default:
      return [...order, ...nulls];
  }
}

export const needsValue = (op: Op) => !['true', 'false', 'null', 'notNull'].includes(op);

const pad = (s: string, n: number) => s.padStart(n, '0');

// date reads 2024-01-31 or 31.01.2024.
function date(s: string): string | undefined {
  const iso = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(s);
  const ru = /^(\d{1,2})\.(\d{1,2})\.(\d{4})$/.exec(s);
  const [y = '', m = '', d = ''] = iso ? iso.slice(1) : ru ? ru.slice(1).reverse() : [];
  if (!y) return undefined;
  const t = new Date(Date.UTC(2000, 0, 1));
  t.setUTCFullYear(Number(y), Number(m) - 1, Number(d));
  const ok = t.getUTCMonth() === Number(m) - 1 && t.getUTCDate() === Number(d);
  return ok ? `${y}-${pad(m, 2)}-${pad(d, 2)}` : undefined;
}

// time reads 9:30, 09:30:15 or 09:30:15.1234 and gives it in full.
function time(s: string): string | undefined {
  const m = /^(\d{1,2}):(\d{2})(?::(\d{2})(?:\.(\d{1,4}))?)?$/.exec(s);
  if (!m) return undefined;
  const [, h = '', min = '', sec = '00', frac = ''] = m;
  if (Number(h) > 23 || Number(min) > 59 || Number(sec) > 59) return undefined;
  return `${pad(h, 2)}:${min}:${sec}.${frac.padEnd(4, '0')}`;
}

// normalize turns a typed value into the form of the cells; undefined when
// it does not suit the column.
export function normalize(kind: Kind, value: string): string | undefined {
  if (kind === 'text') return value === '' ? undefined : value;
  const s = value.trim();
  switch (kind) {
    case 'number': {
      const n = s.replace(/\s/g, '').replace(',', '.');
      return /^-?\d+(\.\d+)?$/.test(n) ? n : undefined;
    }
    case 'date':
      return date(s);
    case 'time':
      return time(s);
    case 'timestamp': {
      const [d = '', t = '00:00', ...rest] = s.split(/\s+/);
      const day = date(d);
      const at = time(t);
      return day && at && rest.length === 0 ? `${day} ${at}` : undefined;
    }
    default:
      return undefined;
  }
}

type Test = (v: unknown) => boolean;

const byOrder: Partial<Record<Op, (c: number) => boolean>> = {
  eq: (c) => c === 0,
  ne: (c) => c !== 0,
  gt: (c) => c > 0,
  ge: (c) => c >= 0,
  lt: (c) => c < 0,
  le: (c) => c <= 0,
};

const isNull = (v: unknown) => v === null || v === undefined;

function compare(kind: Kind, want: string): (v: string | number) => number {
  if (kind === 'number') return (v) => compareDecimal(v, want);
  // CHAR comes padded with spaces; the server ignores them too.
  const w = want.trimEnd();
  return (v) => {
    const s = String(v).trimEnd();
    return s < w ? -1 : s > w ? 1 : 0;
  };
}

// test checks a cell; NULL suits only «пусто», as in SQL.
function test(kind: Kind, op: Op, want: string): Test {
  if (op === 'null') return isNull;
  if (op === 'notNull') return (v) => !isNull(v);
  if (op === 'true' || op === 'false') return (v) => v === (op === 'true');
  const text = (f: (s: string) => boolean): Test => {
    return (v) => (typeof v === 'string' || typeof v === 'number' ? f(String(v)) : false);
  };
  if (op === 'contains') {
    const w = want.toLowerCase();
    return text((s) => s.toLowerCase().includes(w));
  }
  if (op === 'starts') return text((s) => s.startsWith(want));
  const cmp = compare(kind, want);
  const ok = byOrder[op];
  return (v) => (typeof v === 'string' || typeof v === 'number' ? !!ok?.(cmp(v)) : false);
}

// Ready is a condition that can be checked: its value suits the column.
export interface Ready extends Condition {
  kind: Kind;
}

// ready drops the conditions not filled in yet and normalizes the rest.
export function ready(conds: Condition[], types: string[]): Ready[] {
  return conds.flatMap((c) => {
    const kind = kindOf(types[c.col] ?? '');
    if (!needsValue(c.op)) return [{ ...c, kind, value: '' }];
    const value = normalize(kind, c.value);
    return value === undefined ? [] : [{ ...c, kind, value }];
  });
}

// filterRows returns the indexes of the rows that suit the conditions.
export function filterRows(rows: Row[], conds: Ready[]): number[] {
  const groups: ((r: Row) => boolean)[][] = [];
  for (const c of conds) {
    const t = test(c.kind, c.op, c.value);
    const check = (r: Row) => t(r[c.col]);
    const last = groups.at(-1);
    if (c.or || !last) groups.push([check]);
    else last.push(check);
  }
  const out: number[] = [];
  rows.forEach((r, i) => {
    if (groups.some((g) => g.every((f) => f(r)))) out.push(i);
  });
  return out;
}

// newCondition is the first test of the first column.
export function newCondition(types: string[], conds: Condition[]): Condition {
  const op = opsOf(kindOf(types[0] ?? ''))[0] ?? 'null';
  return { id: Math.max(0, ...conds.map((c) => c.id)) + 1, or: false, col: 0, op, value: '' };
}
