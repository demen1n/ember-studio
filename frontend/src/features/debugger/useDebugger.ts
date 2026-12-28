import { useCallback, useEffect, useRef, useState } from 'react';

import { errorText } from '../../shared/errors';
import {
  DebugCancel,
  DebugEnd,
  DebugOpen,
  DebugRun,
  DebugStart,
  DebugUnit,
} from '../../wailsjs/go/api/App';
import type { stepper as dbg } from '../../wailsjs/go/models';
import { api, stepper as models } from '../../wailsjs/go/models';
import type { Row } from '../results/blob';
import type { ParamValues } from '../sql-editor/useSqlRunner';
import { type Breakpoints, pointsOf, toggled, withRows } from './model';

type Mode = 'step' | 'into' | 'out' | 'continue';

const targetOf = (procedure: string, block: string) =>
  api.DebugTarget.createFrom({ procedure, block });

const noLines: ReadonlySet<number> = new Set();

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
  // The sources gone into, by unit; the program itself is not among them.
  const [units, setUnits] = useState<Record<string, api.DebugSource>>({});
  const [level, setLevel] = useState(0); // the frame on the screen
  const [breakpoints, setBreakpoints] = useState<Breakpoints>({});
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
      if (old && old.source !== p.source) setBreakpoints((b) => ({ ...b, '': new Set() }));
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

  // show reads the sources a state needs before it is on the screen. One of a
  // routine changed since the last session loses its breakpoints.
  const show = async (s: dbg.State, known: Record<string, api.DebugSource>) => {
    const next = { ...known };
    for (const { unit } of s.frames) {
      if (unit === '' || unit in next) continue;
      const got = await DebugUnit(connId, docId, unit);
      next[unit] = got;
      const old = units[unit];
      if (old && old.source !== got.source) setBreakpoints((b) => ({ ...b, [unit]: new Set() }));
    }
    setUnits(next);
    setLevel(0);
    setState(s);
  };

  const start = (values: ParamValues) =>
    call(async () => {
      setResult('');
      setState(undefined); // the session before is rolled back
      setRows([]);
      const s = await DebugStart(connId, docId, targetOf(name, block), values);
      take(s.program);
      await show(s.state, {});
    });

  const frame = state?.frames[level];
  const unit = frame?.unit ?? '';
  const source = unit === '' ? program : units[unit];
  const lines = source?.lines ?? [];

  const run = (mode: Mode, o: { line?: number; lasting?: boolean } = {}) =>
    call(async () => {
      const points = pointsOf(breakpoints);
      if (o.line !== undefined) points.push({ unit, line: o.line });
      const s = await DebugRun(
        connId,
        docId,
        models.Command.createFrom({ mode, breakpoints: points, lasting: o.lasting ?? false }),
      );
      await show(s, units);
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
    frame,
    level,
    setLevel,
    unit,
    text: source?.source ?? '',
    lines,
    breakpoints: breakpoints[unit] ?? noLines,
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
      setBreakpoints((b) => ({ ...b, [unit]: toggled(b[unit] ?? noLines, lines, line) }));
    },
    retry: () => {
      setError('');
      setRound((n) => n + 1);
    },
  };
}
