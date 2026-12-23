import type { KeyboardEvent, ReactNode } from 'react';

export interface TabItem<K extends string | number> {
  id: K;
  label: string;
  count?: number; // shown after the label unless it is 0
  disabled?: boolean;
}

interface TabsProps<K extends string | number> {
  items: TabItem<K>[];
  active: K | undefined;
  onChange: (id: K) => void;
  label: string; // what the tabs are of, for screen readers
  className?: string;
  children?: ReactNode; // at the right of the tabs
}

// step finds the tab that a key leads to, past the disabled ones.
function step(e: KeyboardEvent, tabs: HTMLElement[]): HTMLElement | undefined {
  const at = tabs.indexOf(e.target as HTMLElement);
  if (at < 0) return undefined;
  const to = { ArrowLeft: at - 1, ArrowRight: at + 1, Home: 0, End: tabs.length - 1 }[e.key];
  return to === undefined ? undefined : tabs[(to + tabs.length) % tabs.length];
}

// Tabs are the sections of a view: underlined, one stop of the Tab key, the
// arrows go between them.
export function Tabs<K extends string | number>(p: TabsProps<K>) {
  return (
    <div className={`sub-tabs ${p.className ?? ''}`}>
      <div
        className="sub-tabs-list"
        role="tablist"
        aria-label={p.label}
        onKeyDown={(e) => {
          if (e.altKey || e.ctrlKey || e.metaKey) return;
          const list = e.currentTarget.querySelectorAll<HTMLElement>('[role=tab]:not(:disabled)');
          const next = step(e, [...list]);
          if (!next) return;
          e.preventDefault();
          next.focus();
          next.click();
        }}
      >
        {p.items.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={t.id === p.active}
            tabIndex={t.id === p.active || p.active === undefined ? 0 : -1}
            disabled={t.disabled}
            onClick={() => {
              p.onChange(t.id);
            }}
          >
            {t.label}
            {!!t.count && <span className="tab-count">{t.count}</span>}
          </button>
        ))}
      </div>
      {p.children}
    </div>
  );
}
