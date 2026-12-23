// A column type typed in a cell of the grid.
import type { api } from '../../wailsjs/go/models';
import { blankType, type Column, type TypeSpec } from './model';

type Info = Pick<api.TableEditorInfo, 'types' | 'domains' | 'charsets'>;

// synonyms are other names that Firebird takes for the same types.
const synonyms: Record<string, string> = {
  INT: 'INTEGER',
  DEC: 'DECIMAL',
  CHARACTER: 'CHAR',
  'CHARACTER VARYING': 'VARCHAR',
  'CHAR VARYING': 'VARCHAR',
  DOUBLE: 'DOUBLE PRECISION',
  BOOL: 'BOOLEAN',
  'TIMESTAMP WITHOUT TIME ZONE': 'TIMESTAMP',
  'TIME WITHOUT TIME ZONE': 'TIME',
};

const shape =
  /^([A-Z][A-Z0-9 ]*?)\s*(?:\(\s*(\d+)\s*(?:,\s*(\d+)\s*)?\))?(?:\s+(?:CHARACTER SET\s+)?([A-Z][A-Z0-9_]*))?$/;

// maxima of what can be typed in the brackets; the server checks the rest.
const maxLength = 32765;
const maxPrecision = 38;

function parseBlob(text: string, info: Info): TypeSpec | undefined {
  const m =
    /^BLOB(?:\s+(?:SUB_TYPE\s+)?(TEXT|BINARY|0|1))?(?:\s+(?:CHARACTER SET\s+)?(\w+))?$/.exec(text);
  if (!m) return undefined;
  const subType = m[1] === 'TEXT' || m[1] === '1' ? 'TEXT' : 'BINARY';
  const charset = m[2] ?? '';
  if (charset && (subType !== 'TEXT' || !info.charsets.some((c) => c.name === charset))) {
    return undefined;
  }
  return { ...blankType(), name: 'BLOB', subType, charset };
}

// parseType reads a type as it is written in SQL or shown in the grid;
// undefined when it is not one the server has.
export function parseType(typed: string, info: Info): TypeSpec | undefined {
  const text = typed.trim().toUpperCase().replace(/\s+/g, ' ');
  const known = (n: string) => info.types.find((t) => t.name === n);
  const whole = known(synonyms[text] ?? text); // TIMESTAMP WITH TIME ZONE
  if (whole && !whole.length && !whole.precision && whole.name !== 'BLOB') {
    return { ...blankType(), name: whole.name };
  }
  if (text.startsWith('BLOB')) return known('BLOB') && parseBlob(text, info);
  const m = shape.exec(text);
  const name = synonyms[m?.[1] ?? ''] ?? m?.[1] ?? '';
  const t = known(name);
  if (!m || !t) return undefined;
  const [, , first, second, charset = ''] = m;
  if (charset && (!t.text || !info.charsets.some((c) => c.name === charset))) return undefined;
  const type = { ...blankType(), name, charset };
  if (t.length) {
    const length =
      first === undefined && name.endsWith('CHAR') && !name.startsWith('VAR') ? 1 : Number(first);
    return second === undefined && length > 0 && length <= maxLength
      ? { ...type, length }
      : undefined;
  }
  if (!t.precision) return first === undefined ? type : undefined;
  if (name === 'DECFLOAT') {
    const precision = Number(first ?? 34);
    return second === undefined && [16, 34].includes(precision)
      ? { ...type, precision }
      : undefined;
  }
  const precision = Number(first ?? 9);
  const scale = Number(second ?? 0);
  const fits = precision > 0 && precision <= maxPrecision && scale <= precision;
  return fits ? { ...type, precision, scale } : undefined;
}

// onDomain is what changes when a column moves to a domain, or off it with
// ''. It takes the domain's type: the grid shows it, and the same domain
// chosen again changes nothing.
export function onDomain(name: string, info: Info): Partial<Column> {
  const d = info.domains.find((x) => x.name === name);
  return { computed: '', domain: name, ...(d && { type: structuredClone<TypeSpec>(d.type) }) };
}

export const isText = (t: TypeSpec) => t.name.endsWith('CHAR') || t.subType === 'TEXT';

// typedType is the change that a typed text makes: a type or the name of a
// domain. undefined when it is neither.
export function typedType(typed: string, c: Column, info: Info): Partial<Column> | undefined {
  const type = parseType(typed, info);
  if (type) {
    // A collation belongs to a character set.
    const keeps = isText(type) && isText(c.type) && type.charset === c.type.charset;
    return { type, domain: '', collation: keeps ? c.collation : '' };
  }
  const name = typed.trim();
  const d = info.domains.find((x) => x.name === name || x.name === name.toUpperCase());
  return d && onDomain(d.name, info);
}
