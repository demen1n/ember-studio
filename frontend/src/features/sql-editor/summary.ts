import type { query } from '../../wailsjs/go/models';
import { statsSummary } from './stats';
import type { ShownResult } from './useSqlRunner';

// The server reports the rows of these; for a block or a procedure only the
// counters of the tables tell what it changed.
const dmlVerbs = new Set(['INSERT', 'UPDATE', 'DELETE', 'MERGE']);

export interface Summary {
  title: string; // what was done
  time: string;
  detail: string; // changes by kind and the work on the server
}

// changesOf sums the changed records of the user's tables, those changed by
// triggers too; undefined when the server did not report its counters.
export function changesOf(a: query.Analysis | undefined) {
  if (!a?.stats) return undefined;
  const sum = { inserts: 0, updates: 0, deletes: 0 };
  for (const t of a.tables) {
    if (t.system) continue;
    sum.inserts += t.inserts;
    sum.updates += t.updates;
    sum.deletes += t.deletes;
  }
  return sum;
}

type Shown = Pick<ShownResult, 'verb' | 'affected' | 'elapsedMs' | 'columns' | 'stats'>;

// summarize tells the outcome of a statement: affected rows for DML, changed
// records for the rest.
export function summarize(r: Shown, a: query.Analysis | undefined): Summary {
  const c = changesOf(a);
  const total = c ? c.inserts + c.updates + c.deletes : 0;
  const kinds = c
    ? [
        ['INSERT', c.inserts] as const,
        ['UPDATE', c.updates] as const,
        ['DELETE', c.deletes] as const,
      ]
        .filter(([, n]) => n > 0)
        .map(([k, n]) => `${k} ${String(n)}`)
    : [];
  const out = {
    title: `${r.verb} выполнен`,
    time: took(r.elapsedMs),
    detail: statsSummary(r.stats),
  };
  if (dmlVerbs.has(r.verb) && r.affected >= 0) {
    return { ...out, title: `${r.verb} · строк затронуто: ${String(r.affected)}` };
  }
  if (total > 0) {
    out.title = `${r.verb} · записей изменено: ${String(total)}`;
    out.detail = [...kinds, out.detail].filter(Boolean).join(' · ');
  } else if (r.columns.length > 0) {
    out.title = r.verb;
  } else if (r.verb === 'EXECUTE' && c) {
    out.title = 'EXECUTE выполнен · записи не изменены';
  }
  return out;
}

// seconds is a time that still goes on: 7 с, 2 мин 05 с.
export function seconds(ms: number): string {
  const s = Math.floor(ms / 1000);
  if (s < 60) return `${String(s)} с`;
  return `${String(Math.floor(s / 60))} мин ${String(s % 60).padStart(2, '0')} с`;
}

// took is the time of a finished statement.
export const took = (ms: number) =>
  ms < 10_000 ? `${String(ms)} мс` : ms < 60_000 ? `${(ms / 1000).toFixed(1)} с` : seconds(ms);

export function summaryLine(s: Summary): string {
  return [s.title, s.time, s.detail].filter(Boolean).join(' · ');
}
