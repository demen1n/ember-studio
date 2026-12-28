import { useCallback, useEffect, useRef, useState } from 'react';

import { errorText } from '../../shared/errors';
import { DebugCancel, DebugEnd, DebugOpen, DebugRun, DebugStart } from '../../wailsjs/go/api/App';
import type { stepper as dbg } from '../../wailsjs/go/models';
import { api, stepper as models } from '../../wailsjs/go/models';
import type { Row } from '../results/blob';
import type { ParamValues } from '../sql-editor/useSqlRunner';
import { toggled, withRows } from './model';

const targetOf = (procedure: string, block: string) =>
  api.DebugTarget.createFrom({ procedure, block });

// useDebugger is a debugging session of a procedure or, when
// block is its text, of an EXECUTE BLOCK. onBusy tells while the
// server runs something: closing the tab then has to stop it first.
export function useDebugger(
  connId: string,
  docId: string,
  name: string,
  block: string,
  onBusy: (busy: boolean) => void,
) {
  const [program, setProgram] = useState<api.DebugProgram>();
  const [state, setState] = useState<dbg.State>();
  const [rows, setRows] = useState<Row[]>([]);
  const [breakpoints, setBreakpoints] = useState<ReadonlySet<number>>(new Set());
  const [busy, setBusyState] = useState(false);
  const [error, setError] = useState('');
  const [result, setResult] = useState(''); // of the last session
  const [round, setRound] = useState(0);
  const running = useRef(false); // a key may repeat before the next render

  // call runs one request at a time.
  const call = useCallback(
    async (f: () => Promise<void>) => {
      if (running.current) return;
      running.current = true;
      setBusyState(true);
      onBusy(true);
      setError('');
      try {
        await f();
      } catch (e) {
        setError(errorText(e));
      } finally {
        running.current = false;
        setBusyState(false);
        onBusy(false);
      }
    },
    [onBusy],
  );

  // take shows a program; breakpoints of another text would be elsewhere.
  const take = useCallback((p: api.DebugProgram) => {
    setProgram((old) => {
      if (old && old.source !== p.source) setBreakpoints(new Set());
      return p;
    });
  }, []);

  useEffect(() => {
    let current = true;
    DebugOpen(connId, targetOf(name, block)).then(
      (p) => {
        if (current) take(p);
      },
      (e: unknown) => {
        if (current) setError(errorText(e));
      },
    );
    return () => {
      current = false;
    };
  }, [connId, name, block, round, take]);

  const start = (values: ParamValues) =>
    call(async () => {
      setResult('');
      setState(undefined); // the session before is rolled back
      setRows([]);
      const s = await DebugStart(connId, docId, targetOf(name, block), values);
      take(s.program);
      setState(s.state);
    });

  const run = (mode: 'step' | 'continue', o: { line?: number; lasting?: boolean } = {}) =>
    call(async () => {
      const lines = [...breakpoints, ...(o.line === undefined ? [] : [o.line])];
      const s = await DebugRun(
        connId,
        docId,
        models.Command.createFrom({ mode, breakpoints: lines, lasting: o.lasting ?? false }),
      );
      setState(s);
      setRows((old) => withRows(old, s.rows));
    });

  const end = (commit: boolean) =>
    call(async () => {
      await DebugEnd(connId, docId, commit);
      setState(undefined);
      setResult(commit ? 'Изменения сохранены.' : 'Транзакция отладчика откачена.');
    });

  return {
    program,
    state,
    rows,
    breakpoints,
    busy,
    error,
    result,
    start,
    run,
    end,
    cancel: () => {
      DebugCancel(connId, docId).catch((e: unknown) => {
        setError(errorText(e));
      });
    },
    toggle: (line: number) => {
      setBreakpoints((b) => toggled(b, program?.lines ?? [], line));
    },
    retry: () => {
      setError('');
      setRound((n) => n + 1);
    },
  };
}
