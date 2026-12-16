// Script runs, kept outside the views: a run goes on in the core when its
// tab crashes, and the tab that starts again must show and cancel it.
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import type { ScriptDone, ScriptEvent, ScriptProgress } from './events';

// RunOptions of a script run.
export interface RunOptions {
  continueOnError: boolean;
  autoDDL: boolean; // commit each DDL at once, as isql does by default
}

export interface RunState {
  plan?: api.ScriptPlan;
  events: (ScriptEvent | undefined)[];
  running: boolean;
  done?: ScriptDone;
  error: string;
}

// Core is what the runs need of the Go side.
export interface Core {
  run: (connId: string, runId: string, text: string, opt: RunOptions) => Promise<api.ScriptPlan>;
  cancel: (connId: string, runId: string) => Promise<void>;
  onProgress: (fn: (p: ScriptProgress) => void) => void;
  onDone: (fn: (d: ScriptDone) => void) => void;
}

// DoneListener gets the first failed item, for the editor marker.
export type DoneListener = (done: ScriptDone, firstError?: ScriptEvent) => void;

interface Run {
  connId: string;
  runId: string;
  started: Promise<void>; // the core knows the run and can cancel it
  state: RunState;
}

const idle: RunState = { events: [], running: false, error: '' };

function inTab(view: string, tab: string): boolean {
  return view === tab || view.startsWith(`${tab}/`);
}

// runsIn tells whether a script of a tab, or of a query tab in it, is among
// the running ones.
export function runsIn(running: string, tab: string): boolean {
  return running.split('\n').some((view) => inTab(view, tab));
}

// ScriptRuns holds the last run of each view. A view is named by the ID of
// its tab, `<editor>/<tab>` for a query tab.
export class ScriptRuns {
  private runs = new Map<string, Run>();
  private listeners = new Set<() => void>();
  private doneListeners = new Map<string, DoneListener>();
  private following = false;

  constructor(private core: Core) {}

  subscribe = (fn: () => void) => {
    this.listeners.add(fn);
    return () => {
      this.listeners.delete(fn);
    };
  };

  state(view: string): RunState {
    return this.runs.get(view)?.state ?? idle;
  }

  // onDone calls fn at the end of the runs of a view, until it is unset.
  onDone(view: string, fn: DoneListener) {
    this.doneListeners.set(view, fn);
    return () => {
      if (this.doneListeners.get(view) === fn) this.doneListeners.delete(view);
    };
  }

  start(view: string, connId: string, text: string, opt: RunOptions) {
    this.follow();
    const runId = `s${crypto.randomUUID().slice(0, 8)}`;
    const answer = this.core.run(connId, runId, text, opt);
    const started = answer.then(
      () => undefined,
      () => undefined,
    );
    this.runs.set(view, { connId, runId, started, state: { ...idle, running: true } });
    this.changed();
    answer.then(
      (plan) => {
        this.update(runId, () => ({ plan }));
      },
      (e: unknown) => {
        this.update(runId, () => ({ running: false, error: errorText(e) }));
      },
    );
  }

  cancel(view: string) {
    const r = this.runs.get(view);
    if (!r?.state.running) return;
    r.started.then(() => this.core.cancel(r.connId, r.runId)).catch(() => undefined);
  }

  // running names the views whose script runs, one a line: a string, so that
  // React can compare it.
  running = (): string =>
    [...this.runs]
      .filter(([, r]) => r.state.running)
      .map(([view]) => view)
      .join('\n');

  // forget drops the runs of a closed tab and of the query tabs in it. What
  // still runs is stopped: nobody could see or cancel it any more.
  forget(tab: string) {
    for (const view of [...this.runs.keys()]) {
      if (!inTab(view, tab)) continue;
      this.cancel(view);
      this.runs.delete(view);
    }
    this.changed();
  }

  private follow() {
    if (this.following) return;
    this.following = true;
    this.core.onProgress((p) => {
      this.update(p.runId, (s) => {
        const events = [...s.events];
        for (const e of p.events) events[e.index] = e;
        return { events };
      });
    });
    this.core.onDone((done) => {
      const view = this.update(done.runId, () => ({ running: false, done }));
      if (view === undefined) return;
      this.doneListeners.get(view)?.(
        done,
        this.state(view).events.find((e) => e?.status === 'error'),
      );
    });
  }

  // update changes a run that is still the last one of its view.
  private update(runId: string, patch: (s: RunState) => Partial<RunState>): string | undefined {
    for (const [view, r] of this.runs) {
      if (r.runId !== runId) continue;
      this.runs.set(view, { ...r, state: { ...r.state, ...patch(r.state) } });
      this.changed();
      return view;
    }
    return undefined;
  }

  private changed() {
    for (const fn of [...this.listeners]) fn();
  }
}
