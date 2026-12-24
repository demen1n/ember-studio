import { useContext, useEffect, useState } from 'react';

import { errorText } from './errors';
import { useRefresh } from './useRefresh';
import { Visible } from './visible';

interface State<T> {
  key: string; // what it was loaded for
  round: number;
  value?: T;
  error: string;
}

// Loaded is a value read from a connection. A failed read keeps the value
// before it.
export interface Loaded<T> {
  value?: T;
  error: string;
  busy: boolean;
  retry: () => void;
}

// useLoaded loads a value for a key and drops the answers for older keys. It
// reads again when the metadata change, a hidden tab once it is shown; see
// useRefresh. An empty key loads nothing.
export function useLoaded<T>(connId: string, key: string, load: () => Promise<T>): Loaded<T> {
  const visible = useContext(Visible);
  const [state, setState] = useState<State<T>>();
  const mine = key !== '' && state?.key === key ? state : undefined;
  const { round, retry } = useRefresh(connId, !!mine?.error, true);
  const fresh = mine?.round === round;

  useEffect(() => {
    if (!key || !visible || fresh) return undefined;
    let current = true;
    load().then(
      (value) => {
        if (current) setState({ key, round, value, error: '' });
      },
      (e: unknown) => {
        if (!current) return;
        setState((s) => ({
          key,
          round,
          value: s?.key === key ? s.value : undefined,
          error: errorText(e),
        }));
      },
    );
    return () => {
      current = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key stands for everything load uses
  }, [key, round, visible, fresh]);

  return { value: mine?.value, error: mine?.error ?? '', busy: key !== '' && !fresh, retry };
}
