import { useCallback, useEffect, useState } from 'react';

import { DeleteProfile, Profiles, SaveProfile } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';

export function useProfiles() {
  const [profiles, setProfiles] = useState<api.Profile[]>([]);
  const [error, setError] = useState('');

  const reload = useCallback(async () => {
    setProfiles(await Profiles());
  }, []);

  useEffect(() => {
    Profiles().then(setProfiles, (e: unknown) => {
      setError(errorText(e));
    });
  }, []);

  const save = useCallback(
    async (input: api.ProfileInput) => {
      const saved = await SaveProfile(input);
      await reload();
      return saved;
    },
    [reload],
  );

  const remove = useCallback(
    async (id: string) => {
      await DeleteProfile(id);
      await reload();
    },
    [reload],
  );

  return { profiles, error, save, remove };
}
