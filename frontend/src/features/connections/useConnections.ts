import { useCallback, useState } from 'react';

import { Connect, Disconnect } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';

export function useConnections() {
  const [connections, setConnections] = useState<api.Connection[]>([]);
  const [activeId, setActiveId] = useState<string>();

  const connect = useCallback(async (profileId: string, password: string) => {
    const conn = await Connect(profileId, password);
    setConnections((list) => [...list, conn]);
    setActiveId(conn.id);
  }, []);

  const disconnect = useCallback(async (connId: string) => {
    await Disconnect(connId);
    setConnections((list) => list.filter((c) => c.id !== connId));
  }, []);

  // Closing the active tab falls back to the newest connection.
  const active = connections.find((c) => c.id === activeId) ?? connections.at(-1);

  return { connections, active, setActiveId, connect, disconnect };
}
