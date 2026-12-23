import type { api } from '../../wailsjs/go/models';
import { fuzzyMatch } from './fuzzy';

export const favoriteGroup = 'favorite';

export interface VisibleItem {
  kind: string; // of the object; the group of favorites mixes them
  item: api.ExplorerItem;
}

export interface VisibleGroup {
  kind: string;
  title: string;
  items: VisibleItem[];
}

// ObjectRef names an object of a database.
export interface ObjectRef {
  kind: string;
  name: string;
}

const same = (a: ObjectRef, b: ObjectRef) => a.kind === b.kind && a.name === b.name;

export const isFavorite = (list: ObjectRef[], f: ObjectRef) => list.some((x) => same(x, f));

// toggled adds an object to the end of the favorites, or takes it away.
export const toggled = <T extends ObjectRef>(list: T[], f: T): T[] =>
  isFavorite(list, f) ? list.filter((x) => !same(x, f)) : [...list, f];

// visibleGroups are the groups of the tree that fit the filter, the favorites
// first. A favorite that the database does not have now is not shown, but
// stays in the settings: it may be created again.
export function visibleGroups(
  tree: api.Explorer | undefined,
  favorites: ObjectRef[],
  filter: string,
  showSystem: boolean,
): VisibleGroup[] {
  const groups = (tree?.groups ?? []).map((g) => ({
    kind: g.kind,
    title: g.title,
    items: g.items
      .filter((it) => (showSystem || !it.system) && fuzzyMatch(it.name, filter))
      .map((item) => ({ kind: g.kind, item })),
  }));
  const chosen = favorites.flatMap((f) => {
    const item = tree?.groups
      .find((g) => g.kind === f.kind)
      ?.items.find((it) => it.name === f.name);
    return item && fuzzyMatch(item.name, filter) ? [{ kind: f.kind, item }] : [];
  });
  return chosen.length > 0
    ? [{ kind: favoriteGroup, title: 'Избранное', items: chosen }, ...groups]
    : groups;
}
