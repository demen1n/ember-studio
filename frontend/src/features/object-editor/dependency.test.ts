import { expect, test } from 'vitest';

import { meta } from '../../wailsjs/go/models';
import { depNote } from './dependency';

test.each([
  [{ kind: 'procedure' }, 'процедура'],
  [{ kind: 'view', fields: ['ID', 'NAME'] }, 'представление: ID, NAME'],
  [
    {
      kind: 'table',
      fields: ['ID'],
      via: [
        { kind: 'column', name: 'TOTAL' },
        { kind: 'check', name: 'CK' },
      ],
    },
    'таблица (столбец TOTAL, CHECK CK): ID',
  ],
  [{ kind: 'domain', via: [{ kind: 'check', name: '' }] }, 'домен (CHECK)'],
  [{ kind: 'collation' }, 'правило сортировки'],
  [{ kind: 'type 42' }, 'объект типа 42'],
])('depNote %#', (d, want) => {
  expect(depNote(meta.Dependency.createFrom({ name: 'X', known: true, ...d }))).toBe(want);
});
