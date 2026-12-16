import { expect, test, vi } from 'vitest';

import type { api } from '../../wailsjs/go/models';
import type { ScriptDone, ScriptEvent, ScriptProgress } from './events';
import { type Core, runsIn, ScriptRuns } from './runs';

const opt = { continueOnError: false, autoDDL: true };
const plan = { items: [] } as unknown as api.ScriptPlan;

function setup(run: Core['run'] = () => Promise.resolve(plan)) {
  let progress: (p: ScriptProgress) => void = () => undefined;
  let done: (d: ScriptDone) => void = () => undefined;
  const ids: string[] = [];
  const cancel = vi.fn<Core['cancel']>(() => Promise.resolve());
  const onProgress = vi.fn((fn: typeof progress) => {
    progress = fn;
  });
  const runs = new ScriptRuns({
    run: (connId, runId, text, o) => {
      ids.push(runId);
      return run(connId, runId, text, o);
    },
    cancel,
    onProgress,
    onDone: (fn) => {
      done = fn;
    },
  });
  return {
    runs,
    ids,
    cancel,
    onProgress,
    progress: (runId: string, ...events: ScriptEvent[]) => {
      progress({ runId, events });
    },
    done: (runId: string) => {
      done({ runId, failed: 1 } as ScriptDone);
    },
  };
}

const event = (index: number, status: ScriptEvent['status']) => ({ index, status }) as ScriptEvent;

test('a view that starts again finds its run and can cancel it', async () => {
  const s = setup();
  const off = s.runs.subscribe(() => undefined);
  const offDone = s.runs.onDone('d1', () => undefined);
  s.runs.start('d1', 'c1', 'select', opt);
  await Promise.resolve();
  s.progress(s.ids[0] ?? '', event(0, 'ok'));

  // The view crashed; events go on.
  off();
  offDone();
  s.progress(s.ids[0] ?? '', event(1, 'error'));
  expect(s.runs.state('d1')).toMatchObject({ plan, running: true });
  expect(s.runs.state('d1').events).toHaveLength(2);
  s.runs.cancel('d1');
  await vi.waitFor(() => {
    expect(s.cancel).toHaveBeenCalledWith('c1', s.ids[0]);
  });

  const onDone = vi.fn();
  s.runs.onDone('d1', onDone);
  s.done(s.ids[0] ?? '');
  expect(s.runs.state('d1').running).toBe(false);
  expect(onDone).toHaveBeenCalledExactlyOnceWith(
    expect.objectContaining({ failed: 1 }),
    event(1, 'error'),
  );
});

test('runs of different views do not mix', () => {
  const s = setup();
  s.runs.start('e1/a', 'c1', 'a', opt);
  s.runs.start('e1/b', 'c1', 'b', opt);
  s.done(s.ids[0] ?? '');
  expect(s.runs.state('e1/a').running).toBe(false);
  expect(s.runs.state('e1/b').running).toBe(true);
  expect(s.onProgress).toHaveBeenCalledOnce();
});

test('a new run ignores events of the one before', () => {
  const s = setup();
  s.runs.start('d1', 'c1', 'a', opt);
  s.done(s.ids[0] ?? '');
  s.runs.start('d1', 'c1', 'b', opt);
  s.progress(s.ids[0] ?? '', event(0, 'ok'));
  s.done(s.ids[0] ?? '');
  expect(s.runs.state('d1')).toEqual({ running: true, events: [], error: '' });
});

test('a run that did not start shows the error', async () => {
  const s = setup(() => Promise.reject(new Error('no connection')));
  s.runs.start('d1', 'c1', 'a', opt);
  await vi.waitFor(() => {
    expect(s.runs.state('d1')).toMatchObject({ running: false, error: 'no connection' });
  });
  s.runs.cancel('d1');
  expect(s.cancel).not.toHaveBeenCalled();
});

test.each([
  ['e1', [false, false, true]],
  ['e1/a', [false, true, true]],
  ['e10', [true, true, false]],
])('forget %s stops its scripts only', async (tab, running) => {
  const s = setup();
  const views = ['e1/a', 'e1/b', 'e10/a'];
  for (const v of views) s.runs.start(v, 'c1', '', opt);
  expect(runsIn(s.runs.running(), tab)).toBe(true);
  s.runs.forget(tab);
  expect(views.map((v) => s.runs.state(v).running)).toEqual(running);
  expect(runsIn(s.runs.running(), tab)).toBe(false);
  const stopped = s.ids.filter((_, i) => !running[i]);
  await vi.waitFor(() => {
    expect(s.cancel.mock.calls).toEqual(stopped.map((id) => ['c1', id]));
  });
});

test('forget waits for the core to know the run', async () => {
  let answer: (p: api.ScriptPlan) => void = () => undefined;
  const s = setup(
    () =>
      new Promise((resolve) => {
        answer = resolve;
      }),
  );
  s.runs.start('d1', 'c1', '', opt);
  s.runs.forget('d1');
  await new Promise((resolve) => setTimeout(resolve, 0));
  expect(s.cancel).not.toHaveBeenCalled();
  answer(plan);
  await vi.waitFor(() => {
    expect(s.cancel).toHaveBeenCalledWith('c1', s.ids[0]);
  });
});

test('forget leaves a finished script alone', async () => {
  const s = setup();
  s.runs.start('d1', 'c1', '', opt);
  s.done(s.ids[0] ?? '');
  expect(s.runs.running()).toBe('');
  s.runs.forget('d1');
  await new Promise((resolve) => setTimeout(resolve, 0));
  expect(s.cancel).not.toHaveBeenCalled();
});
