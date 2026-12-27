import { expect, test } from 'vitest';

import { complete, everyone, type GrantForm, newForm, toggled, toInput } from './grantForm';

const form = (f: Partial<GrantForm>): GrantForm => ({ ...newForm(['SELECT', 'INSERT']), ...f });

test('newForm marks the only privilege', () => {
  expect(newForm(['EXECUTE']).privileges).toEqual(['EXECUTE']);
  expect(newForm(['SELECT', 'INSERT']).privileges).toEqual([]);
});

test('toggled', () => {
  expect(toggled(['A'], 'B')).toEqual(['A', 'B']);
  expect(toggled(['A', 'B'], 'A')).toEqual(['B']);
});

test.each([
  [form({}), false],
  [form({ grantee: 'IVAN' }), false],
  [form({ grantee: '  ', privileges: ['SELECT'] }), false],
  [form({ grantee: 'IVAN', privileges: ['SELECT'] }), true],
  [form({ kind: everyone, privileges: ['SELECT'] }), true],
])('complete %#', (f, want) => {
  expect(complete(f)).toBe(want);
});

test('PUBLIC is a user for the core', () => {
  const f = form({ kind: everyone, grantee: 'left from before', privileges: ['SELECT'] });
  expect(toInput(f)).toEqual({
    kind: 'user',
    grantee: 'PUBLIC',
    privileges: ['SELECT'],
    option: false,
  });
});
