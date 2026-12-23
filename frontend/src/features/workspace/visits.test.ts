import { describe, expect, test } from 'vitest';

import type { Doc } from './useDocs';
import { noVisits, stepped, visited, visitOf, type Visits } from './visits';

const sql = (id: string): Doc => ({ id, type: 'sql', title: id, tabs: [], activeTab: '' });
const table = (id: string, name: string): Doc => ({ id, type: 'object', kind: 'table', name });
const walk = (...docs: Doc[]) => docs.reduce((v, d) => visited(v, visitOf(d)), noVisits);
const here = (v: Visits | undefined) => v?.list[v.at]?.key;

const a = sql('a');
const goods = table('g', 'GOODS');
const b = sql('b');
const all = [a, goods, b];

describe('visits', () => {
  test('steps back and ahead', () => {
    const v = walk(a, goods, b);
    const back = stepped(v, -1, all);
    expect(here(back)).toBe('table:GOODS');
    expect(here(back && stepped(back, -1, all))).toBe('a');
    expect(here(back && stepped(back, 1, all))).toBe('b');
    expect(stepped(v, 1, all)).toBeUndefined();
    expect(stepped(noVisits, -1, all)).toBeUndefined();
  });

  test('showing the same tab again adds nothing', () => {
    expect(walk(a, a).list).toHaveLength(1);
    // The object of a closed tab comes back under another ID.
    expect(walk(goods, table('g2', 'GOODS')).list).toHaveLength(1);
  });

  test('a new visit drops what was ahead', () => {
    const back = stepped(walk(a, goods), -1, all) ?? noVisits;
    const v = visited(back, visitOf(b));
    expect(v.list.map((x) => x.key)).toEqual(['a', 'b']);
  });

  test('closed tabs are passed over, closed objects are not', () => {
    expect(here(stepped(walk(a, b, goods), -1, [a, goods]))).toBe('a');
    expect(here(stepped(walk(goods, a), -1, [a]))).toBe('table:GOODS');
  });

  test('a step always moves: the same place around a closed tab is passed', () => {
    expect(here(stepped(walk(a, goods, b, goods), -1, [a, goods]))).toBe('a');
  });

  test('new objects have no name to be told by', () => {
    expect(walk(table('n1', ''), table('n2', '')).list).toHaveLength(2);
  });

  test('is limited', () => {
    const v = walk(...Array.from({ length: 150 }, (_, i) => sql(String(i))));
    expect(v.list).toHaveLength(100);
    expect(here(v)).toBe('149');
  });
});
