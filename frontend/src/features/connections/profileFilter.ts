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
