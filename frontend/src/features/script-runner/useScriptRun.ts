import { useCallback, useEffect, useRef, useState } from 'react';

import { CancelScript, PrepareScript, RunScript } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { errorText } from '../../shared/errors';
import type { ScriptDone, ScriptEvent, ScriptProgress } from './events';

const newRunId = () => `s${crypto.randomUUID().slice(0, 8)}`;

// RunOptions of a script run.
export interface RunOptions {
  continueOnError: boolean;
  autoDDL: boolean; // commit each DDL at once, as isql does by default
}

// Confirm is a run that waits for the production summary to be accepted.
export interface Confirm {
  plan: api.ScriptPlan;
  start: () => void;
}

export interface ScriptRunEvents {
  // onDone gets the first failed item, for the editor marker.
  onDone?: (done: ScriptDone, firstError?: ScriptEvent) => void;
}

// useScriptRun runs scripts on a connection and follows their progress.
// On a production connection a run waits for the summary to be confirmed.
export function useScriptRun(connId: string, prod: boolean, on: ScriptRunEvents = {}) {
  const [plan, setPlan] = useState<api.ScriptPlan>();
  const [events, setEvents] = useState<(ScriptEvent | undefined)[]>([]);
  const [running, setRunning] = useState(false);
  const [done, setDone] = useState<ScriptDone>();
  const [error, setError] = useState('');
  const [confirm, setConfirm] = useState<Confirm>();
  const runId = useRef('');
  const latest = useRef<(ScriptEvent | undefined)[]>([]);
  const onRef = useRef(on);
  useEffect(() => {
    onRef.current = on;
  });

  useEffect(() => {
    const offProgress = EventsOn('script:progress', (p: ScriptProgress) => {
      if (p.runId !== runId.current) return;
      const next = [...latest.current];
      for (const e of p.events) next[e.index] = e;
      latest.current = next;
      setEvents(next);
    });
    const offDone = EventsOn('script:done', (d: ScriptDone) => {
      if (d.runId !== runId.current) return;
      setRunning(false);
      setDone(d);
      onRef.current.onDone?.(
        d,
        latest.current.find((e) => e?.status === 'error'),
      );
    });
    return () => {
      offProgress();
      offDone();
    };
  }, []);

  const start = useCallback(
    (text: string, opt: RunOptions) => {
      const id = newRunId();
      runId.current = id;
      latest.current = [];
      setEvents([]);
      setDone(undefined);
      setError('');
      setRunning(true);
      RunScript(connId, id, text, opt.continueOnError, opt.autoDDL).then(setPlan, (e: unknown) => {
        setRunning(false);
        setError(errorText(e));
      });
    },
    [connId],
  );

  const run = useCallback(
    (text: string, opt: RunOptions) => {
      if (running) return;
      if (!prod) {
        start(text, opt);
        return;
      }
      PrepareScript(text).then(
        (p) => {
          setConfirm({
            plan: p,
            start: () => {
              setConfirm(undefined);
              start(text, opt);
            },
          });
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      );
    },
    [prod, running, start],
  );

  const cancel = useCallback(() => {
    if (runId.current) void CancelScript(connId, runId.current);
  }, [connId]);

  return {
    plan,
    events,
    running,
    done,
    error,
    confirm,
    run,
    cancel,
    dismissConfirm: () => {
      setConfirm(undefined);
    },
  };
}
