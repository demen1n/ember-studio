import type { api } from '../../wailsjs/go/models';

type Place = Pick<api.Profile, 'host' | 'port' | 'database'>;

export const profilePlace = (p: Place) => `${p.host}:${String(p.port)} ${p.database}`;

// filterProfiles keeps the profiles whose name or place has every word of q.
export function filterProfiles<T extends Place & { name: string }>(list: T[], q: string): T[] {
  const words = q.toLowerCase().split(/\s+/).filter(Boolean);
  return list.filter((p) => {
    const text = `${p.name} ${profilePlace(p)}`.toLowerCase();
    return words.every((w) => text.includes(w));
  });
}

// selectedIndex is the row Enter connects: the chosen profile while it is
// shown, or else the first one not open yet.
export function selectedIndex(shown: { id: string }[], chosen: string | undefined, open: string[]) {
  const i = shown.findIndex((p) => p.id === chosen);
  if (i >= 0) return i;
  return Math.max(
    0,
    shown.findIndex((p) => !open.includes(p.id)),
  );
}
