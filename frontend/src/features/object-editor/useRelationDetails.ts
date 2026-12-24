import { useEffect, useState } from 'react';

import { errorText } from '../../shared/errors';
import { useRefresh } from '../../shared/useRefresh';
import { RelationDetails } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';

// useRelationDetails reads the card of a table or view from the metadata
// cache, again whenever revision changes. An empty name (a table that is
// not created yet) has no details.
export function useRelationDetails(connId: string, kind: string, name: string, revision: unknown) {
  const [details, setDetails] = useState<api.RelationDetails>();
  const [error, setError] = useState('');
  const { round, retry } = useRefresh(connId, error !== '', true);

  useEffect(() => {
    if (!name) return undefined;
    let current = true;
    RelationDetails(connId, kind, name).then(
      (d) => {
        if (!current) return;
        setDetails(d);
        setError('');
      },
      (e: unknown) => {
        if (current) setError(errorText(e));
      },
    );
    return () => {
      current = false;
    };
  }, [connId, kind, name, revision, round]);

  return { details, error, retry };
}
