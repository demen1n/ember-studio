// The table editor model: plain objects that follow internal/ddl. The
// generated classes are only used at the boundary with Go.
import { type api, ddl } from '../../wailsjs/go/models';

export interface TypeSpec {
  name: string;
  length: number;
  precision: number;
  scale: number;
  subType: string;
  segment: number;
  charset: string;
}

export interface Identity {
  always: boolean;
  start: number;
  increment: number;
  restart?: number;
}

export interface Column {
  name: string;
  origName: string;
  domain: string;
  type: TypeSpec;
  collation: string;
  notNull: boolean;
  default: string;
  computed: string;
  identity?: Identity;
  description: string;
}

export interface Key {
  name: string;
  columns: string[] | null;
}

export interface ForeignKey {
  name: string;
  columns: string[] | null;
  refTable: string;
  refColumns: string[] | null;
  onUpdate: string;
  onDelete: string;
}

// refActions are the rules of a foreign key; '' is RESTRICT.
export const refActions = ['', 'CASCADE', 'SET NULL', 'SET DEFAULT', 'NO ACTION'];

export interface Check {
  name: string;
  condition: string;
}

export interface Index {
  name: string;
  unique: boolean;
  descending: boolean;
  active: boolean;
  columns: string[] | null;
  expression: string;
  condition: string;
  description: string;
}

export interface Table {
  name: string;
  temporary: string;
  security: string; // SQL SECURITY of the triggers
  columns: Column[];
  primaryKey?: Key | null;
  uniques: Key[] | null;
  foreignKeys: ForeignKey[] | null;
  checks: Check[] | null;
  indices: Index[] | null;
  description: string;
}

// fromGo copies a generated model into a plain one.
export const fromGo = (t: ddl.Table): Table => structuredClone(t);

export const toGo = (t: Table): ddl.Table => ddl.Table.createFrom(t);

export const sameTable = (a: Table, b: Table) => JSON.stringify(a) === JSON.stringify(b);

export const blankType = (): TypeSpec => ({
  name: 'INTEGER',
  length: 0,
  precision: 0,
  scale: 0,
  subType: '',
  segment: 0,
  charset: '',
});

export const blankColumn = (name: string): Column => ({
  name,
  origName: '',
  domain: '',
  type: blankType(),
  collation: '',
  notNull: false,
  default: '',
  computed: '',
  description: '',
});

// typeText shows a column type in the grid. A column on a domain has the
// domain's type: the domain has a column of its own.
export function typeText(c: Column): string {
  if (c.computed) return `COMPUTED BY (${c.computed})`;
  const t = c.type;
  switch (t.name) {
    case 'NUMERIC':
    case 'DECIMAL':
      return `${t.name}(${String(t.precision)},${String(t.scale)})`;
    case 'DECFLOAT':
      return `DECFLOAT(${String(t.precision)})`;
    case 'CHAR':
    case 'VARCHAR':
    case 'BINARY':
    case 'VARBINARY':
      return `${t.name}(${String(t.length)})${t.charset ? ` ${t.charset}` : ''}`;
    case 'BLOB':
      return `BLOB ${t.subType || 'BINARY'}${t.charset ? ` ${t.charset}` : ''}`;
    default:
      return t.name;
  }
}

// columnState marks a column against the server version.
export function columnState(c: Column, base: Table | null): 'new' | 'changed' | '' {
  const orig = base?.columns.find((o) => o.name === c.origName);
  if (!c.origName || !orig) return 'new';
  return JSON.stringify(orig) === JSON.stringify(c) ? '' : 'changed';
}

// uniqueName gives a name with a number that the list does not have yet.
export function uniqueName(prefix: string, taken: string[]): string {
  for (let i = 1; ; i++) {
    const n = `${prefix}${String(i)}`;
    if (!taken.includes(n)) return n;
  }
}

// moved returns a list with one item moved to another place.
export function moved<T>(list: T[], from: number, to: number): T[] {
  const out = [...list];
  const [item] = out.splice(from, 1);
  if (item !== undefined) out.splice(to, 0, item);
  return out;
}

// stepIn is the row one step away, undefined past the ends.
export function stepIn(row: number, step: number, count: number): number | undefined {
  const next = row + step;
  return next < 0 || next >= count ? undefined : next;
}

// splitNames reads a comma separated list typed by hand.
export const splitNames = (s: string) =>
  s
    .split(',')
    .map((x) => x.trim())
    .filter((x) => x !== '');

// collations lists the collations of a text type, or of the database
// character set when the type has none of its own.
export function collations(info: api.TableEditorInfo, t: TypeSpec): string[] {
  const cs = t.charset || info.charset;
  return info.charsets.find((c) => c.name === cs)?.collations ?? [];
}
