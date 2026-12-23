import { useCallback, useMemo } from 'react';

import { getSettings, updateSettings, useSettings } from '../../app/settings';
import { type ObjectRef, toggled } from './favorites';

// useFavorites are the objects a profile keeps at hand.
export function useFavorites(profileId: string) {
  const all = useSettings((s) => s.favorites);
  const favorites = useMemo<ObjectRef[]>(
    () => all.filter((f) => f.profile === profileId),
    [all, profileId],
  );
  const toggle = useCallback(
    (kind: string, name: string) => {
      const list = getSettings().favorites;
      const own = list.filter((f) => f.profile === profileId);
      const others = list.filter((f) => f.profile !== profileId);
      updateSettings({
        favorites: [...others, ...toggled(own, { profile: profileId, kind, name })],
      });
    },
    [profileId],
  );
  return { favorites, toggle };
}
