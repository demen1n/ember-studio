import { useCallback, useEffect, useRef, useState } from 'react';

import { errorText } from '../../shared/errors';
import type { Row } from './blob';

export interface Page {
  rows: Row[];
  more: boolean;
}

const minFetch = 200;
const allChunk = 10000;
// Reading all rows stops here and asks: a SELECT from a huge table would
// take all the memory.
const pauseEvery = 500_000;

// useResultBuffer keeps the rows read so far from a forward-only cursor and
// reads more only when the grid asks for them or all are wanted.
export function useResultBuffer(first: Page, fetch: (n: number) => Promise<Page>) {
  const buf = useRef({ rows: first.rows, done: !first.more });
  const chain = useRef<Promise<void>>(Promise.resolve());
  const [rows, setRows] = useState(first.rows); // those of buf, for rendering
  const [done, setDone] = useState(!first.more);
  const [reading, setReading] = useState(false); // all the rows
  const [paused, setPaused] = useState(false);
  const [failed, setFailed] = useState(''); // why reading all ended early
  const stopped = useRef(false);

  // The cursor may belong to the next result once the grid is gone.
  useEffect(() => {
    stopped.current = false;
    return () => {
      stopped.current = true;
    };
  }, []);

  // ensure reads until the buffer holds `end` rows or the cursor is done.
  // Calls are queued: the cursor cannot serve two reads at once.
  const ensure = useCallback(
    (end: number, chunk = minFetch) => {
      const read = chain.current.then(async () => {
        const b = buf.current;
        while (!b.done && b.rows.length < end) {
          const page = await fetch(Math.max(chunk, end - b.rows.length));
          b.rows = b.rows.concat(page.rows);
          b.done = !page.more;
          setRows(b.rows);
          setDone(b.done);
        }
      });
      chain.current = read.catch(() => undefined);
      return read;
    },
    [fetch],
  );

  // readAll reads the rest, a chunk at a time, until stop or a pause;
  // calling it again goes on.
  const readAll = useCallback(async () => {
    const b = buf.current;
    if (b.done) return;
    stopped.current = false;
    setReading(true);
    setPaused(false);
    setFailed('');
    const until = b.rows.length + pauseEvery;
    const wanted = () => !b.done && !stopped.current;
    try {
      while (wanted() && b.rows.length < until) await ensure(b.rows.length + 1, allChunk);
      setPaused(wanted());
    } catch (e) {
      setFailed(errorText(e));
    } finally {
      setReading(false);
    }
  }, [ensure]);

  // allRows reads the rest and returns every row; undefined when the reading
  // ended before the result did.
  const allRows = useCallback(async () => {
    await readAll();
    return buf.current.done ? buf.current.rows : undefined;
  }, [readAll]);

  // stop ends readAll after the chunk being read. Cancelling the read on
  // the server would roll back the transaction of the editor.
  const stop = useCallback(() => {
    stopped.current = true;
    setPaused(false);
  }, []);

  return { buf, ensure, readAll, allRows, stop, rows, done, reading, paused, failed };
}
