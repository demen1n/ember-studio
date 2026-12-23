import type { Doc } from './useDocs';

// Visit is a tab that was shown. An object is told by its name, so it can be
// opened again after its tab is closed.
export interface Visit {
  key: string;
  docId: string;
  object?: { kind: string; name: string };
}

export interface Visits {
  list: Visit[];
  at: number; // the shown one, -1 without any
}

export const noVisits: Visits = { list: [], at: -1 };

const maxVisits = 100;

export function visitOf(d: Doc): Visit {
  return d.type === 'object' && d.name !== ''
    ? { key: `${d.kind}:${d.name}`, docId: d.id, object: { kind: d.kind, name: d.name } }
    : { key: d.id, docId: d.id };
}

// visited adds a shown tab. What was ahead is dropped, as in a browser; the
// tab that a step has led to is there already.
export function visited(v: Visits, to: Visit): Visits {
  if (v.list[v.at]?.key === to.key) return v;
  const list = [...v.list.slice(0, v.at + 1), to].slice(-maxVisits);
  return { list, at: list.length - 1 };
}

// stepped is the nearest place back (-1) or ahead (1) that can be shown:
// a tab still open or an object. undefined when there is none.
export function stepped(v: Visits, by: -1 | 1, docs: Doc[]): Visits | undefined {
  const here = v.list[v.at]?.key;
  for (let at = v.at + by; at >= 0 && at < v.list.length; at += by) {
    const to = v.list[at];
    if (to && to.key !== here && (to.object || docs.some((d) => d.id === to.docId))) {
      return { ...v, at };
    }
  }
  return undefined;
}
