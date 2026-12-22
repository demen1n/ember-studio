import { expect, test } from 'vitest';

import { type Loss, lossesByConn, lossesOf } from './tabState';

const no = { running: false, tx: false, edited: false };

test.each<[string, string, Partial<typeof no>, Loss[]]>([
  ['clean', 'sql', {}, []],
  ['open changes', 'sql', { tx: true }, ['tx']],
  ['script in an editor with changes', 'sql', { running: true, tx: true }, ['running', 'tx']],
  ['object edits', 'object', { edited: true }, ['edits']],
  ['unsaved running script', 'script', { running: true, edited: true }, ['running', 'edits']],
  ['import loads', 'import', { edited: true }, ['running']],
])('lossesOf: %s', (_name, type, state, want) => {
  expect(lossesOf(type, { ...no, ...state })).toEqual(want);
});

test('lossesByConn skips clean and closed connections', () => {
  const tab = { docId: 'd1', title: 'SQL', losses: ['tx' as const] };
  const conns = [
    { id: 'c1', name: 'A', env: 'dev' },
    { id: 'c2', name: 'B', env: 'prod' },
    { id: 'c3', name: 'C', env: 'dev' },
  ];
  expect(lossesByConn(conns, { c1: [], c2: [tab], gone: [tab] })).toEqual([
    { connId: 'c2', name: 'B', env: 'prod', tabs: [tab] },
  ]);
});
