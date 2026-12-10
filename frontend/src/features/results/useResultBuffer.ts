import { useCallback, useRef, useState } from 'react';

import type { Row } from './blob';

export interface Page {
  rows: Row[];
  more: boolean;
}

const minFetch = 200;
const allChunk = 10000;

// useResultBuffer keeps the rows read so far from a forward-only cursor and
// reads more only when the grid asks for them.
export function useResultBuffer(first: Page, fetch: (n: number) => Promise<Page>) {
  const buf = useRef({ rows: first.rows, done: !first.more });
  const chain = useRef<Promise<void>>(Promise.resolve());
  const [count, setCount] = useState(first.rows.length);
  const [done, setDone] = useState(!first.more);

  // ensure reads until the buffer holds `end` rows or the cursor is done.
  // Calls are queued: the cursor cannot serve two reads at once.
  const ensure = useCallback(
    (end: number, chunk = minFetch) => {
      chain.current = chain.current.then(async () => {
        const b = buf.current;
        while (!b.done && b.rows.length < end) {
          const page = await fetch(Math.max(chunk, end - b.rows.length));
          b.rows = b.rows.concat(page.rows);
          b.done = !page.more;
          setCount(b.rows.length);
          setDone(b.done);
        }
      });
      return chain.current;
    },
    [fetch],
  );

  const loadAll = useCallback(() => ensure(Number.MAX_SAFE_INTEGER, allChunk), [ensure]);

  return { buf, ensure, loadAll, count, done };
}
