import { expect, test } from 'vitest';

import { api } from '../../wailsjs/go/models';
import { paramLabel, paramNote, startValues } from './params';

const hint = (h: Partial<api.ParamHint>) =>
  new api.ParamHint({
    param: 'ID',
    name: 'ID',
    type: 'INTEGER',
    default: '',
    hasValue: false,
    ...h,
  });

test.each([
  ['nothing known', {}, [], ''],
  ['no default', {}, [hint({})], ''],
  ['a default', {}, [hint({ default: '5', hasValue: true, value: '5' })], '5'],
  ['NULL by default', {}, [hint({ default: 'NULL', hasValue: true })], null],
  ['the last value wins', { ID: '7' }, [hint({ hasValue: true, value: '5' })], '7'],
  ['the last NULL wins', { ID: null }, [hint({ hasValue: true, value: '5' })], null],
])('startValues: %s', (_name, last, hints, want) => {
  expect(startValues(['ID'], last, hints)).toEqual({ ID: want });
});

test.each([
  ['ID', undefined, ':ID'],
  ['2', undefined, '? №2'],
  ['ID', hint({}), ':ID'],
  ['1', hint({}), '? №1 ID'],
  ['_1', hint({ name: 'my id' }), ':_1 my id'],
])('paramLabel(%s)', (name, h, want) => {
  expect(paramLabel(name, h)).toBe(want);
});

test('paramNote', () => {
  expect(paramNote(hint({}))).toBe('INTEGER');
  expect(paramNote(hint({ default: '5' }))).toBe('INTEGER, по умолчанию 5');
});
