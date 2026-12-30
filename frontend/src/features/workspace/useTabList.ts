import { useCallback, useMemo, useRef, useState } from 'react';

import { type QueryTabs, selectTab } from '../sql-editor/queryTabs';
import { seen, tabEntries, tabKey } from './tabEntries';
import type { Doc, SqlDoc } from './useDocs';

// useTabList has the open tabs, those shown last first, for the list of them
// and for the palette.
export function useTabList(
  docs: Doc[],
  active: Doc | undefined,
  patchSql: (id: string, patch: (d: SqlDoc) => SqlDoc) => void,
  showTab: (id: string) => void,
) {
  const activeKey = active && tabKey(active);
  const [known, setKnown] = useState<string[]>([]);
  const recent = activeKey === undefined ? known : seen(known, activeKey);
  if (recent !== known) setKnown(recent);

  const tabs = useMemo(
    () =>
      tabEntries(docs, recent, (id, query) => {
        if (query) patchSql(id, <T extends QueryTabs>(d: T) => selectTab(d, query));
        showTab(id);
      }),
    [docs, recent, patchSql, showTab],
  );
  const others = useMemo(() => tabs.filter((t) => t.key !== activeKey), [tabs, activeKey]);

  const [listed, setListed] = useState(false);
  const before = useRef<Element>(null); // what had the focus
  const open = useCallback(() => {
    before.current = document.activeElement;
    setListed(true);
  }, []);
  // What was picked runs after it and may move the focus on.
  const close = useCallback(() => {
    setListed(false);
    if (before.current instanceof HTMLElement) before.current.focus();
  }, []);

  return { tabs, others, activeKey, listed, open, close };
}
