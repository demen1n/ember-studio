import { describe, expect, test } from 'vitest';

import { api } from '../../wailsjs/go/models';
import { isFavorite, toggled, visibleGroups } from './favorites';

const item = (name: string, system = false) => ({ name, system, inactive: false, detail: '' });
const tree = api.Explorer.createFrom({
  groups: [
    { kind: 'table', title: 'Таблицы', items: [item('GOODS'), item('STOCK'), item('RDB$X', true)] },
    { kind: 'procedure', title: 'Процедуры', items: [item('GOODS')] },
  ],
});
const goods = { kind: 'table', name: 'GOODS' };

describe('toggled', () => {
  test('adds to the end and takes away', () => {
    const one = toggled([{ kind: 'table', name: 'A' }], goods);
    expect(one.map((f) => f.name)).toEqual(['A', 'GOODS']);
    expect(isFavorite(one, goods)).toBe(true);
    expect(toggled(one, goods).map((f) => f.name)).toEqual(['A']);
  });
  test('tells kinds apart', () => {
    expect(isFavorite([goods], { kind: 'procedure', name: 'GOODS' })).toBe(false);
  });
});

describe('visibleGroups', () => {
  const shown = (...args: Parameters<typeof visibleGroups>) =>
    visibleGroups(...args).map((g) => `${g.kind}: ${g.items.map((i) => i.item.name).join(' ')}`);
  const plain = ['table: GOODS STOCK', 'procedure: GOODS'];
  test.each([
    ['no favorites', [], '', false, plain],
    ['favorites first', [goods], '', false, ['favorite: GOODS', ...plain]],
    ['one the database does not have', [{ kind: 'table', name: 'GONE' }], '', false, plain],
    ['a filter', [goods], 'sto', false, ['table: STOCK', 'procedure: ']],
    [
      'a system one, always',
      [{ kind: 'table', name: 'RDB$X' }],
      '',
      false,
      ['favorite: RDB$X', ...plain],
    ],
    ['system objects', [], 'rdb', true, ['table: RDB$X', 'procedure: ']],
  ])('%s', (_name, favorites, filter, system, want) => {
    expect(shown(tree, favorites, filter, system)).toEqual(want);
  });
  test('without a tree', () => {
    expect(visibleGroups(undefined, [goods], '', false)).toEqual([]);
  });
});
