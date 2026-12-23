import { expect, test } from 'vitest';

import { ddl } from '../../wailsjs/go/models';
import { scriptOf, selectable } from './actions';

const st = (sql: string) => ddl.Statement.createFrom({ sql, danger: '' });

test.each([
  ['all', [], 'A;\nB;\n'],
  ['one left out', [0], 'B;\n'],
  ['none', [0, 1], ''],
])('scriptOf: %s', (_name, skipped, want) => {
  expect(scriptOf([st('A'), st('B')], new Set(skipped))).toBe(want);
});

test.each([
  ['alter', false],
  ['drop', false],
  ['clear', false],
  ['triggersOff', true],
  ['indicesOn', true],
] as const)('selectable: %s', (action, want) => {
  expect(selectable(action)).toBe(want);
});
