// DraftSaver saves the drafts of a profile a moment after the last change,
// or at once when the program closes.
export class DraftSaver<T> {
  private pending = new Map<string, { timer: ReturnType<typeof setTimeout>; drafts: () => T }>();

  constructor(
    private save: (profileId: string, drafts: T) => Promise<unknown>,
    private delay: number,
  ) {}

  schedule(profileId: string, drafts: () => T) {
    clearTimeout(this.pending.get(profileId)?.timer);
    const timer = setTimeout(() => void this.run(profileId), this.delay);
    this.pending.set(profileId, { timer, drafts });
  }

  // flush saves what still waits. It does not fail: closing goes on anyway.
  async flush(): Promise<void> {
    await Promise.all([...this.pending.keys()].map((id) => this.run(id)));
  }

  private async run(profileId: string): Promise<void> {
    const p = this.pending.get(profileId);
    if (!p) return;
    clearTimeout(p.timer);
    this.pending.delete(profileId);
    try {
      await this.save(profileId, p.drafts());
    } catch {
      // the next change saves again
    }
  }
}
