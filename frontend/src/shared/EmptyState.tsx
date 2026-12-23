import type { ReactNode } from 'react';

// EmptyState is a line in the middle of a view that has nothing to show;
// without a text the view is still loading.
export function EmptyState({ children = 'Загрузка…' }: { children?: ReactNode }) {
  return <div className="empty muted">{children}</div>;
}
