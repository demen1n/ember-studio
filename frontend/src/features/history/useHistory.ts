import { useLoaded } from '../../shared/useLoaded';
import { ObjectHistory, VersionText } from '../../wailsjs/go/api/App';

// useHistory lists the versions of an object, again after a compile.
export function useHistory(connId: string, kind: string, name: string, revision: string) {
  const key = name && [connId, kind, name, revision].join('\n');
  return useLoaded(connId, key, () => ObjectHistory(connId, kind, name));
}

// useVersionText reads the text of a version; none without an id.
export function useVersionText(connId: string, id?: number) {
  const key = id === undefined ? '' : `${connId}\n${String(id)}`;
  return useLoaded(connId, key, () => VersionText(connId, id ?? 0));
}
