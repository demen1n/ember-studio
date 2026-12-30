type Listener = (profileId: string, error?: unknown) => void;

interface Pending<T> {
  timer?: ReturnType<typeof setTimeout>; // none after a failure: the next change or flush saves
  drafts: () => T;
}

// DraftSaver saves the drafts of a profile a moment after the last change,
// or at once when the program closes. The saves of a profile go one after
// another: an older one never ends up over a newer one.
export class DraftSaver<T> {
  private pending = new Map<string, Pending<T>>();
  private saving = new Map<string, Promise<void>>(); // the last save of each profile
  private failed = new Map<string, unknown>(); // errors of the last saves
  private listeners = new Set<Listener>();

  constructor(
    private save: (profileId: string, drafts: T) => Promise<unknown>,
    private delay: number,
  ) {}

  // subscribe tells the outcome of every save.
  subscribe(f: Listener): () => void {
    this.listeners.add(f);
    return () => {
      this.listeners.delete(f);
    };
  }

  schedule(profileId: string, drafts: () => T) {
    clearTimeout(this.pending.get(profileId)?.timer);
    const timer = setTimeout(() => {
      this.start(profileId);
    }, this.delay);
    this.pending.set(profileId, { timer, drafts });
  }

  // flush saves what still waits, and ends when the saves under way have
  // ended too. It does not fail but returns the errors: what was not saved
  // still waits.
  async flush(): Promise<unknown[]> {
    for (const id of [...this.pending.keys()]) this.start(id);
    await Promise.all(this.saving.values());
    return [...this.failed.values()];
  }

  // isFailed tells that the last save of a profile failed.
  isFailed = (profileId: string) => this.failed.has(profileId);

  private start(profileId: string) {
    const p = this.pending.get(profileId);
    if (!p) return;
    clearTimeout(p.timer);
    this.pending.delete(profileId);
    const before = this.saving.get(profileId) ?? Promise.resolve();
    this.saving.set(
      profileId,
      before.then(() => this.run(profileId, p.drafts)),
    );
  }

  private async run(profileId: string, drafts: () => T): Promise<void> {
    let error: unknown;
    try {
      await this.save(profileId, drafts());
      this.failed.delete(profileId);
    } catch (e) {
      error = e;
      this.failed.set(profileId, e);
      if (!this.pending.has(profileId)) this.pending.set(profileId, { drafts });
    }
    this.listeners.forEach((f) => {
      f(profileId, error);
    });
  }
}
