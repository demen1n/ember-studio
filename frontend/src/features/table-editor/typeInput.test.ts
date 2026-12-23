import { expect, test } from 'vitest';

import { blankColumn, type TypeSpec, typeText } from './model';
import { parseType, typedType } from './typeInput';

const type = (name: string, length = false, precision = false, text = false) => ({
  name,
  length,
  precision,
  text,
  since: 3,
});
const info = {
  types: [
    type('INTEGER'),
    type('CHAR', true, false, true),
    type('VARCHAR', true, false, true),
    type('BINARY', true),
    type('NUMERIC', false, true),
    type('DECIMAL', false, true),
    type('DECFLOAT', false, true),
    type('DOUBLE PRECISION'),
    type('TIMESTAMP'),
    type('TIMESTAMP WITH TIME ZONE'),
    type('BLOB', false, false, true),
  ],
  charsets: [
    { name: 'UTF8', collations: [] },
    { name: 'WIN1251', collations: [] },
  ],
  domains: [
    { name: 'D_MONEY', type: { ...spec('NUMERIC'), precision: 15, scale: 2 } },
    { name: 'integer_list', type: spec('INTEGER') },
  ],
} as unknown as Parameters<typeof parseType>[1];

function spec(name: string): TypeSpec {
  return { name, length: 0, precision: 0, scale: 0, subType: '', segment: 0, charset: '' };
}

test.each([
  ['int', { name: 'INTEGER' }],
  [' double  precision ', { name: 'DOUBLE PRECISION' }],
  ['timestamp with time zone', { name: 'TIMESTAMP WITH TIME ZONE' }],
  ['varchar(80)', { name: 'VARCHAR', length: 80 }],
  ['VARCHAR ( 80 ) character set win1251', { name: 'VARCHAR', length: 80, charset: 'WIN1251' }],
  ['character varying(5) utf8', { name: 'VARCHAR', length: 5, charset: 'UTF8' }],
  ['char', { name: 'CHAR', length: 1 }],
  ['numeric(15,2)', { name: 'NUMERIC', precision: 15, scale: 2 }],
  ['decimal(9)', { name: 'DECIMAL', precision: 9 }],
  ['decfloat', { name: 'DECFLOAT', precision: 34 }],
  ['blob', { name: 'BLOB', subType: 'BINARY' }],
  ['blob sub_type text', { name: 'BLOB', subType: 'TEXT' }],
  ['BLOB TEXT UTF8', { name: 'BLOB', subType: 'TEXT', charset: 'UTF8' }],
])('parseType: %s', (typed, want) => {
  expect(parseType(typed, info)).toEqual({ ...spec(''), ...want });
});

test.each([
  '',
  'varchar',
  'varchar(0)',
  'varchar(10,2)',
  'varchar(10) klingon',
  'integer(5)',
  'integer utf8',
  'numeric(5,9)',
  'decfloat(20)',
  'binary(4) utf8',
  'blob binary utf8',
  'boolean', // the server does not have it
  'int; drop table x',
])('parseType refuses %j', (typed) => {
  expect(parseType(typed, info)).toBeUndefined();
});

test('what the grid shows is read back', () => {
  for (const text of ['VARCHAR(80) UTF8', 'NUMERIC(15,2)', 'BLOB TEXT', 'DECFLOAT(16)']) {
    const t = parseType(text, info);
    expect(t && typeText({ ...blankColumn('A'), type: t })).toBe(text);
  }
});

const col = {
  ...blankColumn('A'),
  type: { ...spec('VARCHAR'), length: 5 },
  collation: 'UNICODE_CI',
};

test.each([
  ['varchar(9)', 'UNICODE_CI'],
  ['varchar(9) utf8', ''],
  ['int', ''],
])('typedType: %s leaves the collation %j', (typed, collation) => {
  expect(typedType(typed, col, info)).toMatchObject({ collation });
});

test('typedType takes a domain by its name', () => {
  expect(typedType('d_money', col, info)).toMatchObject({
    domain: 'D_MONEY',
    type: { precision: 15 },
  });
  expect(typedType('integer_list', col, info)).toMatchObject({ domain: 'integer_list' });
  expect(typedType('int', col, info)).toMatchObject({ domain: '', type: { name: 'INTEGER' } });
  expect(typedType('nothing', col, info)).toBeUndefined();
});
