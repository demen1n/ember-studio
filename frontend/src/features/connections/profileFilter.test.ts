import { expect, test } from 'vitest';

import { filterProfiles, selectedIndex } from './profileFilter';

const p = (name: string, host: string, database: string) => ({ name, host, port: 3050, database });
const list = [p('Склад — тест', 'alpha', 'stock'), p('Бухгалтерия', 'beta', 'acc')];

test.each([
  ['', ['Склад — тест', 'Бухгалтерия']],
  ['склад', ['Склад — тест']],
  ['BETA', ['Бухгалтерия']],
  ['тест alpha', ['Склад — тест']],
  ['склад beta', []],
])('filterProfiles(%j)', (q, names) => {
  expect(filterProfiles(list, q).map((x) => x.name)).toEqual(names);
});

test.each([
  ['nothing chosen', 'a,b,c', undefined, [], 0],
  ['the first one not open', 'a,b,c', undefined, ['a', 'b'], 2],
  ['all are open', 'a,b,c', undefined, ['a', 'b', 'c'], 0],
  ['chosen, though open', 'a,b,c', 'b', ['b'], 1],
  ['chosen, moved by a change of the list', 'c,a,b', 'b', [], 2],
  ['chosen is filtered out or deleted', 'a,c', 'b', ['a'], 1],
  ['chosen is gone, the rest are open', 'a', 'b', ['a'], 0],
])('selectedIndex: %s', (_, ids, chosen, open, want) => {
  expect(
    selectedIndex(
      ids.split(',').map((id) => ({ id })),
      chosen,
      open,
    ),
  ).toBe(want);
});
