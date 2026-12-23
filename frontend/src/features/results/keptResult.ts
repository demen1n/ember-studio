import { useSyncExternalStore } from 'react';

import type { ResultData } from './diff';

// KeptResult is a result put aside to compare others with, of any query tab
// and connection. There is one, in memory: it goes with the program.
export interface KeptResult extends ResultData {
  source: string; // where it came from, for people
}

let kept: KeptResult | undefined;
const listeners = new Set<() => void>();

export function keepResult(r: KeptResult | undefined) {
  kept = r;
  listeners.forEach((f) => {
    f();
  });
}

const subscribe = (f: () => void) => {
  listeners.add(f);
  return () => {
    listeners.delete(f);
  };
};

export const useKeptResult = () => useSyncExternalStore(subscribe, () => kept);
