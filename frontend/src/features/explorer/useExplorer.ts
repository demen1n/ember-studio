import { useCallback, useEffect, useMemo, useState } from 'react';

import { Explorer, RefreshMetadata } from '../../wailsjs/go/api/App';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { useRefresh } from '../../shared/useRefresh';
import { type ObjectRef, type VisibleGroup, visibleGroups } from './favorites';

export function useExplorer(connId: string, favorites: ObjectRef[]) {
  const [tree, setTree] = useState<api.Explorer>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const { round } = useRefresh(connId, error !== '');
  const [filter, setFilter] = useState('');
  const [showSystem, setShowSystem] = useState(false);
  // revision grows with every metadata load: cached details reload after it.
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    Explorer(connId).then(
      (t) => {
        setTree(t);
        setError('');
        setLoading(false);
      },
      (e: unknown) => {
        setError(errorText(e));
        setLoading(false);
      },
    );
  }, [connId, round]);

  // Committed DDL and refresh reload the cache on the Go side; pick up the
  // new tree.
  useEffect(
    () =>
      EventsOn('meta:changed', (id: string) => {
        if (id !== connId) {
          return;
        }
        Explorer(connId).then(
          (t) => {
            setTree(t);
            setError('');
            setRevision((r) => r + 1);
          },
          (e: unknown) => {
            setError(errorText(e));
          },
        );
      }),
    [connId],
  );

  const refresh = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      await RefreshMetadata(connId);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setLoading(false);
    }
  }, [connId]);

  const groups = useMemo<VisibleGroup[]>(
    () => visibleGroups(tree, favorites, filter, showSystem),
    [tree, favorites, filter, showSystem],
  );

  return {
    groups,
    loading,
    error,
    filter,
    setFilter,
    showSystem,
    setShowSystem,
    refresh,
    revision,
  };
}
