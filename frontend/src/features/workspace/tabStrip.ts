import { selectTab } from '../sql-editor/queryTabs';
import type { Doc } from './useDocs';

// step goes over the strip as it is on the screen: the query tabs of an
// editor stand between its neighbours. Round the end it starts again.
export function step(docs: Doc[], activeId: string | undefined, by: -1 | 1) {
  const strip = docs.flatMap((d) =>
    d.type === 'sql' ? d.tabs.map((t) => ({ doc: d.id, tab: t.id })) : [{ doc: d.id, tab: '' }],
  );
  const doc = docs.find((d) => d.id === activeId);
  const tab = doc?.type === 'sql' ? doc.activeTab : '';
  const at = strip.findIndex((s) => s.doc === activeId && s.tab === tab);
  const next = strip[(at + by + strip.length) % strip.length];
  if (at < 0 || !next) return { docs, activeId };
  return {
    docs: docs.map((d) => (d.id === next.doc && d.type === 'sql' ? selectTab(d, next.tab) : d)),
    activeId: next.doc,
  };
}
