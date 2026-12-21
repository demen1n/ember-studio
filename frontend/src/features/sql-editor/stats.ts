import type { config, fb } from '../../wailsjs/go/models';
import { statTerms, type StatKey } from '../../shared/statTerms';

type Stats = fb.Stats | config.ExecStats;

// statsSummary is the work of a statement in a line: page fetches and
// records read with and without an index, then pages read from disk.
export function statsSummary(s: Stats | undefined): string {
  if (!s) return '';
  const part = (k: StatKey & keyof Stats) => `${statTerms[k].word} ${String(s[k])}`;
  const parts = [part('fetches'), part('idxReads')];
  if (s.seqReads > 0) parts.push(part('seqReads'));
  if (s.reads > 0) parts.push(part('reads'));
  return parts.join(' · ');
}
