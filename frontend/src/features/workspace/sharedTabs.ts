import type { config } from '../../wailsjs/go/models';
import { isCopy, isEditKept, nextId, restore, toDrafts } from './drafts';
import type { Doc } from './useDocs';

export interface Shown {
  docs: Doc[];
  activeId?: string;
}

// Share is the part of one connection in the tabs of its profile.
export interface Share {
  // tabs are those to start with: what the file has for the first connection
  // of a profile, what a closed one left behind for a later one.
  tabs: Promise<Shown>;
  update: (shown: Shown) => void;
  close: () => void;
}

interface Profile {
  live: Map<symbol, Shown>; // by share
  left: Shown; // tabs that no connection shows
  ready: boolean; // the file is read: before that nothing may replace it
  loading: Promise<void>;
  activeId?: string; // the tab shown last
}

interface Files {
  // read gives undefined when the file is older than what was to be saved.
  read: (profileId: string) => Promise<config.Draft[] | undefined>;
  save: (profileId: string, drafts: () => config.Draft[]) => void;
}

// SharedTabs keeps the tabs of each profile together. Its connections write
// one file, so whatever one of them changes is saved with the tabs of all.
export class SharedTabs {
  private profiles = new Map<string, Profile>();

  constructor(private files: Files) {}

  open(profileId: string): Share {
    // Without a connection the file is read again: scripts may have changed.
    const known = this.profiles.get(profileId);
    const p = known && known.live.size > 0 ? known : this.start(profileId, known?.left);
    const key = Symbol(profileId);
    p.live.set(key, { docs: [] });
    return {
      tabs: p.loading.then(() => {
        if (!p.live.has(key)) return { docs: [] }; // closed meanwhile: they stay for the others
        const mine = p.left;
        p.left = { docs: [] };
        p.live.set(key, mine);
        return mine;
      }),
      update: (shown) => {
        if (!p.live.has(key)) return;
        p.live.set(key, shown);
        p.activeId = shown.activeId;
        this.save(profileId, p);
      },
      close: () => {
        const mine = p.live.get(key);
        if (!mine) return;
        p.live.delete(key);
        const kept = leave(mine);
        p.left = {
          docs: [...p.left.docs, ...kept.docs],
          activeId: kept.activeId ?? p.left.activeId,
        };
      },
    };
  }

  // start reads the tabs of a profile; left are those of its last connection,
  // for when they did not get to the file.
  private start(profileId: string, left: Shown = { docs: [] }): Profile {
    const p: Profile = {
      live: new Map(),
      left,
      ready: false,
      loading: Promise.resolve(),
    };
    p.loading = this.files
      .read(profileId)
      .then((drafts) => {
        if (drafts) p.left = restore(drafts, []);
      })
      .finally(() => {
        p.ready = true;
      });
    this.profiles.set(profileId, p);
    return p;
  }

  private save(profileId: string, p: Profile) {
    if (p.ready) this.files.save(profileId, () => toDrafts(together(p), p.activeId));
  }
}

// together lists the tabs of all connections, those shown by several of them
// once, unless their edits differ. An empty editor, which every connection starts with, is not worth
// keeping next to the tabs of another one.
function together(p: Profile): Doc[] {
  const parts = [...p.live.values(), p.left].filter((s) => s.docs.length > 0);
  const out: Doc[] = [];
  for (const d of parts.flatMap((s) => s.docs)) {
    if (parts.length > 1 && isBlank(d)) continue;
    const same = out.findIndex((o) => isCopy(o, d));
    if (same < 0) out.push(d);
    else if (isBetter(d, out[same], p.activeId)) out[same] = d;
  }
  return out.length > 0 ? out : (parts[0]?.docs ?? []);
}

// Of two tabs of one object the one with edits is kept, then the one shown.
const isBetter = (d: Doc, than: Doc | undefined, activeId?: string) =>
  than === undefined || isEditKept(d) !== isEditKept(than) ? isEditKept(d) : d.id === activeId;

const isBlank = (d: Doc) => d.type === 'sql' && d.tabs.every((t) => t.text.trim() === '');

// leave prepares the tabs of a closed connection for another one: under new
// IDs, which also name transactions and runs, and with nothing left to do.
// Tabs that are not kept after a restart are not kept here either.
function leave(shown: Shown): Shown {
  const out: Shown = { docs: [] };
  for (const d of shown.docs) {
    if (isBlank(d) || toDrafts([d]).length === 0) continue;
    const id = nextId();
    if (d.id === shown.activeId) out.activeId = id;
    if (d.type === 'sql') out.docs.push({ ...d, id, autorun: false });
    else if (d.type === 'object') out.docs.push({ ...d, id, goto: undefined });
    else out.docs.push({ ...d, id });
  }
  return out;
}
