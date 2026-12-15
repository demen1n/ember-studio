import { useCallback, useEffect, useRef, useState } from 'react';

import { errorText } from '../../shared/errors';
import { Monitor } from '../../wailsjs/go/api/App';
import type { monitor } from '../../wailsjs/go/models';

// useMonitor takes snapshots of the monitoring tables: when the view is
// shown, on demand and every interval seconds (0: never). The next snapshot
// waits for the one before it, and a hidden view takes none: on a busy
// server a snapshot is not free.
export function useMonitor(connId: string, visible: boolean, interval: number) {
  const [snapshot, setSnapshot] = useState<monitor.Snapshot>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const running = useRef<Promise<void>>(undefined);

  const refresh = useCallback((): Promise<void> => {
    if (running.current) return running.current;
    setBusy(true);
    const run = Monitor(connId)
      .then(
        (s) => {
          setSnapshot(s);
          setError('');
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      )
      .finally(() => {
        running.current = undefined;
        setBusy(false);
      });
    running.current = run;
    return run;
  }, [connId]);

  useEffect(() => {
    if (!visible) return undefined;
    let timer = 0;
    let stopped = false;
    const tick = () => {
      void refresh().then(() => {
        if (!stopped && interval > 0) timer = window.setTimeout(tick, interval * 1000);
      });
    };
    timer = window.setTimeout(tick, 0);
    return () => {
      stopped = true;
      window.clearTimeout(timer);
    };
  }, [visible, interval, refresh]);

  return { snapshot, error, busy, refresh, setError };
}
