import { useCallback, useEffect, useState, useSyncExternalStore } from 'react';

import { PrepareScript } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import type { DoneListener, RunOptions } from './runs';
import { scriptRuns } from './scriptRuns';

// Confirm is a run that waits for the production summary to be accepted.
export interface Confirm {
  plan: api.ScriptPlan;
  start: () => void;
}

export interface ScriptRunEvents {
  onDone?: DoneListener;
}

// useScriptRun runs scripts on a connection and follows their progress.
// view names the tab: one that starts again after a crash finds its run.
// On a production connection a run waits for the summary to be confirmed.
export function useScriptRun(
  connId: string,
  view: string,
  prod: boolean,
  on: ScriptRunEvents = {},
) {
  const state = useSyncExternalStore(scriptRuns.subscribe, () => scriptRuns.state(view));
  const [prepareError, setPrepareError] = useState('');
  const [confirm, setConfirm] = useState<Confirm>();
  const { onDone } = on;
  useEffect(() => (onDone ? scriptRuns.onDone(view, onDone) : undefined), [view, onDone]);

  const start = useCallback(
    (text: string, opt: RunOptions) => {
      setPrepareError('');
      scriptRuns.start(view, connId, text, opt);
    },
    [connId, view],
  );

  const run = useCallback(
    (text: string, opt: RunOptions) => {
      if (scriptRuns.state(view).running) return;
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
          setPrepareError(errorText(e));
        },
      );
    },
    [prod, view, start],
  );

  const cancel = useCallback(() => {
    scriptRuns.cancel(view);
  }, [view]);

  return {
    ...state,
    error: prepareError || state.error,
    confirm,
    run,
    cancel,
    dismissConfirm: () => {
      setConfirm(undefined);
    },
  };
}
