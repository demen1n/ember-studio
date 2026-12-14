// Query tabs of an SQL editor: pure operations on the editor state. The
// tabs share the editor transaction; each has its own text and result.

export interface QueryTab {
  id: string;
  title: string;
  text: string;
}

export interface QueryTabs {
  tabs: QueryTab[];
  activeTab: string;
}

// Tab IDs name the result of the tab on the Go side: `<editor>/<tab>`.
export const newTabId = () => `q${crypto.randomUUID().slice(0, 8)}`;

const titleRe = /^Запрос (\d+)$/;

// nextTitle numbers a new tab after the highest "Запрос N".
export function nextTitle(tabs: QueryTab[]): string {
  const n = tabs.reduce((m, t) => Math.max(m, Number(titleRe.exec(t.title)?.[1] ?? 0)), 0);
  return `Запрос ${String(n + 1)}`;
}

export function newTab(tabs: QueryTab[], text = ''): QueryTab {
  return { id: newTabId(), title: nextTitle(tabs), text };
}

export function addTab<T extends QueryTabs>(d: T): T {
  const tab = newTab(d.tabs);
  return { ...d, tabs: [...d.tabs, tab], activeTab: tab.id };
}

// closeTab removes a tab; the last one stays. The neighbour opens.
export function closeTab<T extends QueryTabs>(d: T, id: string): T {
  const i = d.tabs.findIndex((t) => t.id === id);
  if (i < 0 || d.tabs.length === 1) return d;
  const tabs = d.tabs.filter((t) => t.id !== id);
  const activeTab =
    d.activeTab === id ? (tabs[Math.min(i, tabs.length - 1)]?.id ?? d.activeTab) : d.activeTab;
  return { ...d, tabs, activeTab };
}

export function selectTab<T extends QueryTabs>(d: T, id: string): T {
  return d.tabs.some((t) => t.id === id) ? { ...d, activeTab: id } : d;
}

// stepTab opens the next (+1) or previous (-1) tab, round the end.
export function stepTab<T extends QueryTabs>(d: T, delta: number): T {
  const n = d.tabs.length;
  const i = d.tabs.findIndex((t) => t.id === d.activeTab);
  return { ...d, activeTab: d.tabs[(((i + delta) % n) + n) % n]?.id ?? d.activeTab };
}

export function renameTab<T extends QueryTabs>(d: T, id: string, title: string): T {
  const t = title.trim();
  if (!t) return d;
  return { ...d, tabs: d.tabs.map((x) => (x.id === id ? { ...x, title: t } : x)) };
}

// moveTab puts tab id at the place of tab to.
export function moveTab<T extends QueryTabs>(d: T, id: string, to: string): T {
  const from = d.tabs.findIndex((t) => t.id === id);
  const at = d.tabs.findIndex((t) => t.id === to);
  if (from < 0 || at < 0 || from === at) return d;
  const tabs = [...d.tabs];
  const [tab] = tabs.splice(from, 1);
  if (!tab) return d;
  tabs.splice(at, 0, tab);
  return { ...d, tabs };
}

export function setTabText<T extends QueryTabs>(d: T, id: string, text: string): T {
  return { ...d, tabs: d.tabs.map((x) => (x.id === id ? { ...x, text } : x)) };
}
