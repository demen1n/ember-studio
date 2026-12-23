import { fuzzyMatch } from '../explorer/fuzzy';

// Entry is a line of the palette.
export interface Entry {
  key: string;
  label: string;
  detail: string;
  hint?: string; // a key combination
  icon?: string;
  first?: boolean; // before the others that fit as well
  last?: boolean; // after the others, such as system objects
  run: () => void;
}

// score is how well text fits a query in lower case, the less the better;
// undefined when it does not.
export function score(text: string, query: string): number | undefined {
  const t = text.toLowerCase();
  if (t === query) return 0;
  if (t.startsWith(query)) return 1;
  const at = t.indexOf(query);
  if (at > 0) {
    for (let i = at; i > 0; i = t.indexOf(query, i + 1)) {
      if (/[\s_$.:]/.test(t.charAt(i - 1))) return 2; // a word begins there
    }
    return 3;
  }
  return fuzzyMatch(t, query) ? 4 : undefined;
}

// best returns the entries that fit a query, the best ones first, up to max.
// Among equals the shorter name wins: it is closer to what was typed.
export function best(entries: Entry[], query: string, max: number): Entry[] {
  const q = query.trim().toLowerCase();
  if (q === '') {
    const main = entries.filter((e) => !e.last);
    return [...main.filter((e) => e.first), ...main.filter((e) => !e.first)].slice(0, max);
  }
  const found: { e: Entry; s: number }[] = [];
  for (const e of entries) {
    const s = score(e.label, q);
    if (s !== undefined) found.push({ e, s: e.last ? s + 10 : s });
  }
  return found
    .sort(
      (a, b) =>
        a.s - b.s ||
        Number(b.e.first ?? 0) - Number(a.e.first ?? 0) ||
        a.e.label.length - b.e.label.length ||
        cmp(a.e, b.e),
    )
    .slice(0, max)
    .map((f) => f.e);
}

const cmp = (a: Entry, b: Entry) => (a.label < b.label ? -1 : a.label > b.label ? 1 : 0);
