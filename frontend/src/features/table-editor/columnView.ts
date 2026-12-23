// What the grid of columns shows besides the editable fields: the marks of
// keys and the definition of the selected column.
import { type Column, type ForeignKey, type Table, type TypeSpec } from './model';

export type KeyKind = 'PK' | 'FK' | 'UQ';

export interface KeyMark {
  kind: KeyKind;
  name: string; // of the constraint
  hint: string;
}

const list = (cols: string[] | null | undefined) => (cols ?? []).join(', ');

// keyMarks gives, by column name, the keys the column is part of: primary
// first, then unique, then foreign, in the order of the table.
export function keyMarks(t: Table): Map<string, KeyMark[]> {
  const out = new Map<string, KeyMark[]>();
  const add = (cols: string[] | null | undefined, m: KeyMark) => {
    for (const c of cols ?? []) out.set(c, [...(out.get(c) ?? []), m]);
  };
  const pk = t.primaryKey;
  if (pk) add(pk.columns, { kind: 'PK', name: pk.name, hint: `Первичный ключ ${pk.name}` });
  for (const k of t.uniques ?? []) {
    add(k.columns, { kind: 'UQ', name: k.name, hint: `Уникальный ключ ${k.name}` });
  }
  for (const k of t.foreignKeys ?? []) {
    const hint = `Внешний ключ ${k.name} → ${k.refTable}(${list(k.refColumns)})`;
    add(k.columns, { kind: 'FK', name: k.name, hint });
  }
  return out;
}

// typeName is a type as Firebird writes it, without the character set.
export function typeName(t: TypeSpec): string {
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
      return `${t.name}(${String(t.length)})`;
    case 'BLOB':
      return `BLOB SUB_TYPE ${t.subType || 'BINARY'}`;
    default:
      return t.name;
  }
}

const typeSQL = (t: TypeSpec) =>
  t.charset ? `${typeName(t)} CHARACTER SET ${t.charset}` : typeName(t);

// columnDefinition is the column as in CREATE TABLE. A column on a domain
// shows the domain's type in a comment: that is what the server stores.
export function columnDefinition(c: Column): string {
  const parts = [c.name];
  if (c.computed) {
    parts.push(`COMPUTED BY (${c.computed})`);
  } else {
    parts.push(c.domain ? `${c.domain} /* ${typeSQL(c.type)} */` : typeSQL(c.type));
    if (c.identity) {
      parts.push(`GENERATED ${c.identity.always ? 'ALWAYS' : 'BY DEFAULT'} AS IDENTITY`);
    }
    if (c.default) parts.push(`DEFAULT ${c.default}`);
    if (c.notNull && !c.identity) parts.push('NOT NULL');
    if (c.collation) parts.push(`COLLATE ${c.collation}`);
  }
  return parts.join(' ');
}

// mentions tells whether an SQL text has the name as a word. It may be a
// word of a string or a comment: good enough for a hint.
function mentions(sql: string, name: string): boolean {
  return sql
    .toUpperCase()
    .split(/[^\p{L}\p{N}_$]+/u)
    .includes(name.toUpperCase());
}

// columnParts lists what of the table itself has the column: keys, indices
// and checks, with the edits not applied yet.
export function columnParts(t: Table, name: string): string[] {
  const keys = (keyMarks(t).get(name) ?? []).map((m) => m.hint);
  const indices = (t.indices ?? [])
    .filter(
      (ix) =>
        (ix.columns ?? []).includes(name) ||
        mentions(ix.expression, name) ||
        mentions(ix.condition, name),
    )
    .map((ix) => `Индекс ${ix.name}`);
  const checks = (t.checks ?? [])
    .filter((c) => mentions(c.condition, name))
    .map((c) => `CHECK ${c.name}`);
  const computed = t.columns
    .filter((c) => c.name !== name && mentions(c.computed, name))
    .map((c) => `Вычисляемый столбец ${c.name}`);
  return [...keys, ...indices, ...checks, ...computed];
}

export interface Target {
  key: string; // the name of the foreign key
  table: string;
  column: string;
}

// targetOf is what a foreign key gives a column for.
const targetOf = (k: ForeignKey, at: number): Target => ({
  key: k.name,
  table: k.refTable,
  column: k.refColumns?.[at] ?? '',
});

// targets gives, by column name, what the foreign keys lead to.
export function targets(t: Table): Map<string, Target[]> {
  const out = new Map<string, Target[]>();
  for (const k of t.foreignKeys ?? []) {
    (k.columns ?? []).forEach((c, i) => {
      out.set(c, [...(out.get(c) ?? []), targetOf(k, i)]);
    });
  }
  return out;
}
