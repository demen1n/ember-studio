import { isFavorite, type ObjectRef } from '../explorer/favorites';
import type { api } from '../../wailsjs/go/models';
import { memberGoto, type OpenObject } from '../workspace/goto';
import type { Entry } from './rank';

export const kindNames: Record<string, string> = {
  table: 'таблица',
  view: 'представление',
  procedure: 'процедура',
  function: 'функция',
  package: 'пакет',
  trigger: 'триггер',
  generator: 'генератор',
  exception: 'исключение',
  domain: 'домен',
  role: 'роль',
  index: 'индекс',
};

// objectEntries lists the objects of the explorer tree. A routine of a
// package opens the package at it.
export function objectEntries(
  tree: api.Explorer,
  favorites: ObjectRef[],
  open: OpenObject,
): Entry[] {
  return tree.groups.flatMap((g) =>
    g.items.flatMap((it) => {
      const kind = kindNames[g.kind] ?? g.title;
      const run = () => {
        open(g.kind, it.name);
      };
      const own: Entry = {
        key: `${g.kind}:${it.name}`,
        label: it.name,
        detail: it.detail ? `${kind}, ${it.detail}` : kind,
        icon: g.kind,
        first: isFavorite(favorites, { kind: g.kind, name: it.name }),
        last: it.system,
        run,
      };
      const members = (it.members ?? []).map((m): Entry => ({
        key: `${g.kind}:${it.name}.${m.kind}:${m.name}`,
        label: `${it.name}.${m.name}`,
        detail: `${kindNames[m.kind] ?? m.kind} пакета`,
        icon: m.kind,
        last: it.system,
        run: () => {
          open(g.kind, it.name, memberGoto(m.kind, m.name));
        },
      }));
      return [own, ...members];
    }),
  );
}
