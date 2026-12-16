import { expect, test } from 'vitest';

import { api } from '../../wailsjs/go/models';
import { constraintIndex } from './constraintIndex';

const details = api.RelationDetails.createFrom({
  keys: [
    { name: 'PK_T', kind: 'PRIMARY KEY', fields: 'ID', index: 'PK_T' },
    { name: 'UQ_1', kind: 'UNIQUE', fields: 'A, B', index: 'IX_1' },
    { name: 'UQ_2', kind: 'UNIQUE', fields: 'A, B', index: 'IX_2' },
  ],
  indices: [{ name: 'PK_T' }, { name: 'IX_1' }, { name: 'IX_2' }],
});

test.each<[string, Parameters<typeof constraintIndex>, string | undefined]>([
  ['by name', [details, 'UNIQUE', 'UQ_2', ['A', 'B']], 'IX_2'],
  ['renamed: by columns', [details, 'PRIMARY KEY', 'PK_NEW', ['ID']], 'PK_T'],
  ['other columns', [details, 'PRIMARY KEY', 'PK_T', ['A']], undefined],
  ['other kind', [details, 'UNIQUE', 'PK_T', ['ID']], undefined],
  ['not loaded', [undefined, 'UNIQUE', 'UQ_1', ['A', 'B']], undefined],
])('constraintIndex: %s', (_, args, want) => {
  expect(constraintIndex(...args)?.name).toBe(want);
});
