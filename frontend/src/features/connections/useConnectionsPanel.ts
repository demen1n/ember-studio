import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { useConnections } from './useConnections';
import { useProfiles } from './useProfiles';

type Editing = { mode: 'closed' } | { mode: 'new' } | { mode: 'edit'; profile: api.Profile };

// Glues profiles, open connections and the dialogs of the connections panel.
export function useConnectionsPanel() {
  const profiles = useProfiles();
  const conns = useConnections();
  const [editing, setEditing] = useState<Editing>({ mode: 'closed' });
  const [askPassword, setAskPassword] = useState<api.Profile>();
  const [error, setError] = useState('');

  async function run(action: () => Promise<unknown>) {
    setError('');
    try {
      await action();
    } catch (e) {
      setError(errorText(e));
    }
  }

  function connect(p: api.Profile, password = '') {
    if (!p.hasPassword && password === '') {
      setAskPassword(p);
      return;
    }
    setAskPassword(undefined);
    void run(() => conns.connect(p.id, password));
  }

  function remove(p: api.Profile) {
    if (window.confirm(`Удалить подключение «${p.name}»?`)) {
      void run(() => profiles.remove(p.id));
    }
  }

  async function save(input: api.ProfileInput) {
    await profiles.save(input);
    setEditing({ mode: 'closed' });
  }

  return {
    profiles: profiles.profiles,
    connections: conns.connections,
    active: conns.active,
    select: conns.setActiveId,
    disconnect: (id: string) => void run(() => conns.disconnect(id)),
    connect,
    remove,
    save,
    editing,
    setEditing,
    askPassword,
    setAskPassword,
    error: error || profiles.error,
    clearError: () => {
      setError('');
    },
  };
}
