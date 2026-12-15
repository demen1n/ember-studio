import type { api } from '../../wailsjs/go/models';

// The server's names of the constraint kinds.
export type KeyKind = 'PRIMARY KEY' | 'UNIQUE' | 'FOREIGN KEY';

// constraintIndex finds the index that supports a key on the server: by the
// name of the key, or by its columns when the key was renamed. A key that
// is not on the server yet has none.
export function constraintIndex(
  details: api.RelationDetails | undefined,
  kind: KeyKind,
  name: string,
  columns: string[] | null,
): api.IndexRow | undefined {
  if (!details) return undefined;
  const fields = (columns ?? []).join(', ');
  const keys = details.keys.filter((k) => k.kind === kind && k.fields === fields);
  const key = keys.find((k) => k.name === name) ?? keys[0];
  return key && details.indices.find((ix) => ix.name === key.index);
}

export const sortTitle = (descending: boolean) => (descending ? 'По убыванию' : 'По возрастанию');
