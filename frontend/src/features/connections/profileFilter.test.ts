import { expect, test } from 'vitest';

import { filterProfiles } from './profileFilter';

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
