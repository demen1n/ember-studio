import { useCallback, useRef, useState } from 'react';

import { errorText } from '../../shared/errors';
import type { api } from '../../wailsjs/go/models';
import type { ScriptDone, ScriptEvent } from '../script-runner/events';
import { useScriptRun } from '../script-runner/useScriptRun';
import type { Action } from './context';

// Asked is an action whose script is shown; plan comes from the server.
export interface Asked {
  action: Action;
  plan?: api.ObjectPlan;
  error: string;
}

// useActionHost keeps the one dialog of a workspace that shows the script of
// an action and runs it. It closes by itself only when all went well.
export function useActionHost(connId: string) {
  const [asked, setAsked] = useState<Asked>();
  const seq = useRef(0);

  const onDone = useCallback((done: ScriptDone, first?: ScriptEvent) => {
    if (done.failed === 0 && !done.canceled && !done.error) {
      setAsked(undefined);
      return;
    }
    const error = first?.error?.message ?? (done.error || 'Прервано');
    setAsked((a) => a && { ...a, error });
  }, []);
  const runner = useScriptRun(connId, `actions:${connId}`, false, { onDone });

  const { running } = runner;
  const ask = useCallback(
    (action: Action) => {
      if (running) return;
      const mine = ++seq.current;
      const show = (patch: Partial<Asked>) => {
        if (mine === seq.current) setAsked({ action, error: '', ...patch });
      };
      show({});
      action.plan().then(
        (plan) => {
          show({ plan });
        },
        (e: unknown) => {
          show({ error: errorText(e) });
        },
      );
    },
    [running],
  );

  return {
    asked,
    ask,
    running,
    ready: runner.events.filter((e) => e?.status === 'ok').length,
    startError: runner.error,
    run: () => {
      if (!asked?.plan) return;
      setAsked({ ...asked, error: '' });
      runner.run(asked.plan.script, { continueOnError: false, autoDDL: asked.plan.plan.steps });
    },
    cancel: () => {
      if (running) {
        runner.cancel();
        return;
      }
      seq.current++;
      setAsked(undefined);
    },
  };
}
