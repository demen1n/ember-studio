import { expect, test } from 'vitest';

import { query } from '../../wailsjs/go/models';
import { summarize, summaryLine } from './summary';

const work = (t: Partial<query.TableWork>) => ({
  name: 'T',
  system: false,
  seqReads: 0,
  idxReads: 0,
  inserts: 0,
  updates: 0,
  deletes: 0,
  ...t,
});
const analysis = (...tables: Partial<query.TableWork>[]) =>
  query.Analysis.createFrom({ execMs: 1, fetchMs: 0, stats: {}, tables: tables.map(work) });
const col = query.Column.createFrom({ name: 'N', type: 'LONG' });

test.each([
  ['dml', 'UPDATE', 5, false, analysis({ updates: 7 }), 'UPDATE · строк затронуто: 5 · 12 мс'],
  ['dml without rows', 'DELETE', 0, false, analysis(), 'DELETE · строк затронуто: 0 · 12 мс'],
  [
    'block',
    'EXECUTE',
    0,
    false,
    analysis({ updates: 3 }, { inserts: 2 }, { system: true, updates: 9 }),
    'EXECUTE · записей изменено: 5 · 12 мс · INSERT 2 · UPDATE 3',
  ],
  [
    'block with rows',
    'EXECUTE',
    -1,
    true,
    analysis({ deletes: 1 }),
    'EXECUTE · записей изменено: 1 · 12 мс · DELETE 1',
  ],
  ['idle block', 'EXECUTE', 0, false, analysis(), 'EXECUTE выполнен · записи не изменены · 12 мс'],
  ['no counters', 'EXECUTE', 0, false, undefined, 'EXECUTE выполнен · 12 мс'],
  ['select', 'SELECT', -1, true, analysis({ seqReads: 4 }), 'SELECT · 12 мс'],
  ['ddl', 'CREATE', 0, false, analysis({ system: true, inserts: 4 }), 'CREATE выполнен · 12 мс'],
])('summary: %s', (_name, verb, affected, rows, a, want) => {
  const r = { verb, affected, elapsedMs: 12, columns: rows ? [col] : [], stats: undefined };
  expect(summaryLine(summarize(r, a))).toBe(want);
});
