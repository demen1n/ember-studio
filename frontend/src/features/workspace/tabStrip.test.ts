import { expect, test } from 'vitest';

import { step } from './tabStrip';
import type { Doc } from './useDocs';

const sql = (activeTab: string): Doc => ({
  id: 'q',
  type: 'sql',
  title: 'SQL',
  tabs: ['1', '2'].map((id) => ({ id, title: id, text: '' })),
  activeTab,
});
const table: Doc = { id: 't', type: 'object', kind: 'table', name: 'T' };
const at = ({ docs, activeId }: { docs: Doc[]; activeId?: string }) => {
  const d = docs.find((x) => x.id === activeId);
  return d?.type === 'sql' ? `${d.id}${d.activeTab}` : d?.id;
};

test.each([
  ['to the next query', '1', 'q', 1, 'q2'],
  ['out of the editor', '2', 'q', 1, 't'],
  ['round the end, to the first query', '2', 't', 1, 'q1'],
  ['back to the last query', '1', 't', -1, 'q2'],
  ['back round the start', '1', 'q', -1, 't'],
] as const)('%s', (_name, query, active, by, want) => {
  expect(at(step([sql(query), table], active, by))).toBe(want);
});

test('the only tab stays, without tabs nothing happens', () => {
  expect(at(step([table], 't', 1))).toBe('t');
  expect(step([], undefined, 1).activeId).toBeUndefined();
});
