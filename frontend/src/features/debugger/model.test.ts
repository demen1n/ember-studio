import { expect, test } from 'vitest';

import { stepper as dbg } from '../../wailsjs/go/models';
import { maxRows, notes, pointsOf, toggled, valueText, withRows } from './model';

test.each([
  ['a statement', [], 4, [4]],
  ['a line without one goes down', [], 5, [6]],
  ['below the last one there is nothing', [], 9, []],
  ['the second click takes it away', [4, 6], 4, [6]],
  ['a click above an existing one takes that away', [6], 5, []],
])('breakpoint: %s', (_, set, line, want) => {
  expect([...toggled(new Set(set), [2, 4, 6], line)]).toEqual(want);
});

test.each([
  [null, 'NULL'],
  ['', ''],
  [0, '0'],
  [false, 'FALSE'],
  ['12.50', '12.50'],
  [{ blob: 'text', size: 5000, preview: 'abc' }, 'abc… [BLOB, байт: 5000]'],
  [{ blob: 'binary', size: 7 }, '[BLOB, байт: 7]'],
])('value %j', (v, want) => {
  expect(valueText(v)).toBe(want);
});

test('rows are kept up to a limit', () => {
  const many = Array.from({ length: maxRows - 1 }, (_, i) => [i]);
  const got = withRows(many, [['a'], ['b']]);
  expect(got).toHaveLength(maxRows);
  expect(got.at(-1)).toEqual(['a']);
  expect(withRows(got, [['c']])).toBe(got);
});

const state = (s: Partial<dbg.State>) =>
  dbg.State.createFrom({ status: 'paused', vars: [], rows: [], ...s });

test.each([
  ['a plain stop', {}, []],
  ['the end', { status: 'finished' }, ['info']],
  ['an error', { status: 'failed', error: 'E' }, ['error', 'info']],
  ['what it cannot do', { refusal: 'X' }, ['warn']],
  ['a lasting change', { lasting: 'X' }, ['warn']],
  ['a function that ended', { returned: { name: 'F', value: null } }, ['info']],
  ['a call left to the server', { note: 'X' }, ['info']],
  ['a cancel in a long loop', { interrupted: true, late: true }, ['info', 'warn']],
])('notes: %s', (_, s, want) => {
  expect(notes(state(s as Partial<dbg.State>)).map((n) => n.kind)).toEqual(want);
});

test('breakpoints of all sources', () => {
  expect(pointsOf({ '': new Set([2]), P: new Set([3, 1]), Q: new Set() })).toEqual([
    { unit: '', line: 2 },
    { unit: 'P', line: 3 },
    { unit: 'P', line: 1 },
  ]);
});

test('a handled error says that WHEN was not run', () => {
  const s = state({ status: 'failed', error: 'E', handled: true });
  expect(notes(s)[1]?.text).toContain('WHEN');
});
