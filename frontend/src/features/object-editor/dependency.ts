import type { meta } from '../../wailsjs/go/models';
import { kindTitles } from './kindTitles';

const viaTitles: Record<string, string> = {
  column: 'столбец',
  check: 'CHECK',
  'foreign key': 'внешний ключ',
  index: 'индекс',
};

// kindTitle names a kind; the server may have types unknown here.
export function kindTitle(kind: string): string {
  const unknown = /^type (\d+)$/.exec(kind);
  return unknown ? `объект типа ${unknown[1] ?? ''}` : (kindTitles[kind] ?? kind);
}

// depOrigin is the kind of an object and which parts of it make the
// dependency.
export function depOrigin(d: meta.Dependency): string {
  const via = (d.via ?? []).map((v) => `${viaTitles[v.kind] ?? v.kind} ${v.name}`.trim());
  return kindTitle(d.kind) + (via.length > 0 ? ` (${via.join(', ')})` : '');
}

// depNote is what stands after the name in the list of dependencies: with
// the fields used.
export function depNote(d: meta.Dependency): string {
  const fields = d.fields ?? [];
  return depOrigin(d) + (fields.length > 0 ? `: ${fields.join(', ')}` : '');
}
