import { type ReactNode, useState } from 'react';

// Lazy draws its children once they are needed and keeps them from then on.
export function Lazy({ needed, children }: { needed: boolean; children: ReactNode }) {
  const [drawn, setDrawn] = useState(needed);
  if (needed && !drawn) setDrawn(true);
  return drawn || needed ? children : null;
}
