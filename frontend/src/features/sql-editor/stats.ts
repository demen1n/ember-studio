import type { config, fb } from '../../wailsjs/go/models';

type Stats = fb.Stats | config.ExecStats;

// statsSummary is the work of a statement in a line: page fetches and
// records read with and without an index.
export function statsSummary(s: Stats | undefined): string {
  if (!s) return '';
  const parts = [`fetches ${String(s.fetches)}`, `чтений по индексу ${String(s.idxReads)}`];
  if (s.seqReads > 0) parts.push(`без индекса ${String(s.seqReads)}`);
  if (s.reads > 0) parts.push(`с диска ${String(s.reads)}`);
  return parts.join(' · ');
}
