import { describe, expect, test } from 'vitest';

import { query } from '../../wailsjs/go/models';
import { diffResults, guessKey, type ResultData, sharedColumns } from './diff';

const data = (names: string, ...rows: unknown[][]): ResultData => ({
  columns: names.split(' ').map((n) => {
    const [name = '', type = 'VARYING'] = n.split(':');
    return query.Column.createFrom({ name, type });
  }),
  rows,
});
const compare = (a: ResultData, b: ResultData, key?: number[]) => {
  const { shared } = sharedColumns(a.columns, b.columns);
  const d = diffResults(a, b, shared, key ?? guessKey(a, b, shared));
  return {
    ...d,
    rows: d.rows.map((r) => [
      r.status,
      (r.b ?? r.a)?.[0],
      ...r.changed.map((i) => shared[i]?.name ?? ''),
    ]),
  };
};

describe('sharedColumns', () => {
  test('matches by name, in any order', () => {
    const s = sharedColumns(data('ID A X').columns, data('A ID Y').columns);
    expect(s.shared.map((c) => [c.name, c.a, c.b])).toEqual([
      ['ID', 0, 1],
      ['A', 1, 0],
    ]);
    expect([s.onlyA, s.onlyB]).toEqual([['X'], ['Y']]);
  });
  test('the same name twice', () => {
    const s = sharedColumns(data('A A').columns, data('A A A').columns);
    expect(s.shared.map((c) => [c.a, c.b])).toEqual([
      [0, 0],
      [1, 1],
    ]);
    expect(s.onlyB).toEqual(['A']);
  });
});

describe('guessKey', () => {
  test.each([
    ['the first column', data('ID N', [1, 'a'], [2, 'a']), data('ID N', [1, 'a']), [0]],
    ['another one', data('N ID', ['a', 1], ['a', 2]), data('N ID', ['a', 1]), [1]],
    ['none: repeated', data('N', ['a'], ['a']), data('N', ['a']), []],
    ['none: NULL', data('N', [null]), data('N', ['a']), []],
  ])('%s', (_name, a, b, want) => {
    expect(guessKey(a, b, sharedColumns(a.columns, b.columns).shared)).toEqual(want);
  });
});

describe('diffResults', () => {
  test('added, removed, changed', () => {
    const a = data('ID N V', [1, 'a', 'x'], [2, 'b', 'x'], [3, 'c', null]);
    const b = data('ID N V', [4, 'd', 'x'], [3, 'c', ''], [1, 'a', 'x']);
    expect(compare(a, b)).toEqual({
      rows: [
        ['removed', 2],
        ['changed', 3, 'V'],
        ['added', 4],
      ],
      same: 1,
      ambiguous: 0,
    });
  });

  test('numbers are compared as numbers, text as text', () => {
    const a = data('ID P:INT64 S', [1, '10.50', '1.0'], [2, '100', 'a']);
    const b = data('ID P:DOUBLE S', [1, 10.5, '1'], [2, '100.00', 'a']);
    expect(compare(a, b).rows).toEqual([['changed', 1, 'S']]);
  });

  test('texts of BLOBs by their hash', () => {
    const blob = (hash: string) => ({ blob: 'text', size: 9000, preview: 'same', hash });
    const a = data('ID T', [1, blob('x')], [2, blob('x')]);
    expect(compare(a, data('ID T', [1, blob('x')], [2, blob('y')])).rows).toEqual([
      ['changed', 2, 'T'],
    ]);
  });

  test('without a key whole rows are counted', () => {
    const a = data('N', ['a'], ['a'], ['b']);
    expect(compare(a, data('N', ['a'], ['b'], ['b']))).toEqual({
      rows: [
        ['removed', 'a'],
        ['added', 'b'],
      ],
      same: 2,
      ambiguous: 0,
    });
  });

  test('a key that repeats is reported', () => {
    const a = data('N V', ['a', 1], ['a', 2]);
    const d = compare(a, data('N V', ['a', 1], ['a', 3]), [0]);
    expect(d.rows).toEqual([['changed', 'a', 'V']]);
    expect(d.ambiguous).toBe(4);
  });
});
