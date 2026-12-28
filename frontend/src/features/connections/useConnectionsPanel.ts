import { useCallback, useRef, useState } from 'react';

import { CancelConnect } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { lossesByConn, type LostTab } from '../workspace/tabState';
import { useConnections } from './useConnections';
import { useProfiles } from './useProfiles';

type Editing = { mode: 'closed' } | { mode: 'new' } | { mode: 'edit'; profile: api.Profile };

// AskPassword is a connect, or a reconnect of connId, waiting for a password.
export interface AskPassword {
  profile: api.Profile;
  connId?: string;
}

// Dropping is a disconnect or reconnect waiting for the user to accept that
// the tabs listed lose their changes.
export interface Dropping {
  reconnect: boolean;
  conn: api.Connection;
  tabs: string[];
}

// Glues profiles, open connections and the dialogs of the connections panel.
export function useConnectionsPanel() {
  const profiles = useProfiles();
  const conns = useConnections();
  const [editing, setEditing] = useState<Editing>({ mode: 'closed' });
  const [askPassword, setAskPassword] = useState<AskPassword>();
  const [removing, setRemoving] = useState<api.Profile>(); // waits for a yes
  const [dropping, setDropping] = useState<Dropping>();
  const [busy, setBusy] = useState<string>(); // connection being closed or reopened
  const [reopening, setReopening] = useState<api.Profile>(); // of a reconnect
  const [error, setError] = useState('');
  const [picking, setPicking] = useState(false); // the dialog of one more connection
  const [connecting, setConnecting] = useState<api.Profile[]>([]);
  // tabStates has, by connection, the tabs with changes a disconnect loses.
  const [tabStates, setTabStates] = useState<Record<string, LostTab[]>>({});

  async function run(action: () => Promise<unknown>) {
    setError('');
    try {
      await action();
    } catch (e) {
      setError(errorText(e));
    }
  }

  // Those the user stopped: their error is not news.
  const stopped = useRef(new Set<string>());
  function opening(profileId: string, action: () => Promise<unknown>) {
    stopped.current.delete(profileId);
    return run(() =>
      action().catch((e: unknown) => {
        if (!stopped.current.has(profileId)) throw e;
      }),
    );
  }
  function cancelConnect(profileId: string) {
    stopped.current.add(profileId);
    void run(() => CancelConnect(profileId));
  }

  function connect(p: api.Profile, password = '') {
    if (connecting.some((x) => x.id === p.id)) return;
    if (!p.hasPassword && password === '') {
      setAskPassword({ profile: p });
      return;
    }
    setAskPassword(undefined);
    setPicking(false);
    setConnecting((list) => [...list, p]);
    void opening(p.id, () => conns.connect(p.id, password)).finally(() => {
      setConnecting((list) => list.filter((x) => x.id !== p.id));
    });
  }

  function reopen(conn: api.Connection, password = '') {
    const p = profiles.profiles.find((x) => x.id === conn.profileId);
    if (!p) {
      setError('Подключение удалено из списка: переподключиться нельзя');
      return;
    }
    if (!p.hasPassword && password === '') {
      setAskPassword({ profile: p, connId: conn.id });
      return;
    }
    setAskPassword(undefined);
    setBusy(conn.id);
    setReopening(p);
    void opening(p.id, () => conns.reconnect(conn.id, password)).finally(() => {
      setBusy(undefined);
      setReopening(undefined);
    });
  }

  function drop(conn: api.Connection, reconnect: boolean) {
    setDropping(undefined);
    if (reconnect) reopen(conn);
    else {
      setBusy(conn.id); // the server may take seconds to stop a statement
      void run(() => conns.disconnect(conn.id)).finally(() => {
        setBusy(undefined);
      });
    }
  }

  // request asks first when tabs of the connection have changes.
  function request(connId: string, reconnect: boolean) {
    const conn = conns.connections.find((c) => c.id === connId);
    if (!conn) return;
    const tabs = (tabStates[connId] ?? []).map((t) => t.title);
    if (tabs.length > 0) setDropping({ reconnect, conn, tabs });
    else drop(conn, reconnect);
  }

  function remove() {
    setRemoving(undefined);
    if (removing) void run(() => profiles.remove(removing.id));
  }

  async function save(input: api.ProfileInput) {
    await profiles.save(input);
    setEditing({ mode: 'closed' });
  }

  const reportTabs = useCallback((connId: string, state: LostTab[]) => {
    setTabStates((m) => ({ ...m, [connId]: state }));
  }, []);

  return {
    profiles: profiles.profiles,
    profilesLoaded: profiles.loaded,
    connections: conns.connections,
    active: conns.active,
    gens: conns.gens,
    offline: conns.offline,
    busy,
    select: conns.setActiveId,
    disconnect: (id: string) => {
      request(id, false);
    },
    reconnect: (id: string) => {
      request(id, true);
    },
    reportTabs,
    // uncommitted lists the tabs of all open connections with uncommitted changes.
    uncommitted: conns.connections.flatMap((c) =>
      (tabStates[c.id] ?? [])
        .filter((t) => t.losses.includes('tx'))
        .map((t) => ({ connId: c.id, docId: t.docId, title: t.title })),
    ),
    // losses lists what closing the program would lose.
    losses: lossesByConn(conns.connections, tabStates),
    picking,
    setPicking,
    connecting,
    reopening,
    cancelConnect,
    dropping,
    acceptDrop: () => {
      if (dropping) drop(dropping.conn, dropping.reconnect);
    },
    cancelDrop: () => {
      setDropping(undefined);
    },
    connect,
    submitPassword: (pw: string) => {
      if (!askPassword) return;
      const conn = conns.connections.find((c) => c.id === askPassword.connId);
      if (conn) reopen(conn, pw);
      else connect(askPassword.profile, pw);
    },
    remove: setRemoving,
    removing,
    acceptRemove: remove,
    cancelRemove: () => {
      setRemoving(undefined);
    },
    save,
    editing,
    setEditing,
    askPassword,
    setAskPassword,
    error: error || profiles.error,
    clearError: () => {
      setError('');
      profiles.clearError();
    },
  };
}
