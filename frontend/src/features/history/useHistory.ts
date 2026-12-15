import { useEffect, useState } from 'react';

import { errorText } from '../../shared/errors';
import { ObjectHistory, VersionText } from '../../wailsjs/go/api/App';
import type { api, history } from '../../wailsjs/go/models';

interface Loaded<T> {
  key: string; // what it was loaded for
  value?: T;
  error: string;
}

// useLoaded loads a value for a key and drops the answers for older keys.
// An empty key loads nothing.
function useLoaded<T>(key: string, load: () => Promise<T>) {
  const [state, setState] = useState<Loaded<T>>();
  useEffect(() => {
    if (!key) return undefined;
    let current = true;
    load().then(
      (value) => {
        if (current) setState({ key, value, error: '' });
      },
      (e: unknown) => {
        if (current) setState({ key, error: errorText(e) });
      },
    );
    return () => {
      current = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key stands for everything load uses
  }, [key]);
  const ready = key !== '' && state?.key === key;
  return { value: ready ? state.value : undefined, error: ready ? state.error : '' };
}

// useHistory lists the versions of an object, again after a compile.
export function useHistory(connId: string, kind: string, name: string, revision: string) {
  const key = name && [connId, kind, name, revision].join('\n');
  return useLoaded<api.ObjectHistory>(key, () => ObjectHistory(connId, kind, name));
}

// useVersionText reads the text of a version; none without an id.
export function useVersionText(connId: string, id?: number) {
  const key = id === undefined ? '' : `${connId}\n${String(id)}`;
  return useLoaded<history.Text>(key, () => VersionText(connId, id ?? 0));
}
