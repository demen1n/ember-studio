import { useEffect, useMemo, useRef, useState } from 'react';

import { errorText } from '../../shared/errors';
import { useLoaded } from '../../shared/useLoaded';
import { CancelRecompile, CompiledObjects, RecompileObjects } from '../../wailsjs/go/api/App';
import { api } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { keyOf, merged, type Row, rowsOf, summary, type Tried } from './model';

interface Progress {
  runId: string;
  done: number;
  total: number;
}

export const refs = (rows: Row[]) =>
  rows.map((r) => new api.ObjectRef({ kind: r.kind, name: r.name }));

// useValidity lists the compiled objects of a database and compiles them.
export function useValidity(connId: string) {
  const list = useLoaded(connId, connId, () => CompiledObjects(connId));
  const [tried, setTried] = useState<ReadonlyMap<string, Tried>>(new Map());
  const [fresh, setFresh] = useState<ReadonlySet<string>>(new Set());
  const [progress, setProgress] = useState<Progress>();
  const [result, setResult] = useState('');
  const [error, setError] = useState('');
  const runId = useRef('');

  useEffect(
    () =>
      EventsOn('compile:progress', (p: Progress) => {
        if (p.runId === runId.current) setProgress(p);
      }),
    [],
  );
  const cancel = () => {
    if (runId.current) void CancelRecompile(runId.current);
  };
  // Nobody could stop the run of a closed tab.
  useEffect(() => cancel, []);

  const { value, retry } = list;
  const rows = useMemo(() => rowsOf(value ?? [], tried), [value, tried]);

  const run = (what: Row[], check: boolean) => {
    const id = `v${crypto.randomUUID().slice(0, 8)}`;
    runId.current = id;
    setProgress({ runId: id, done: 0, total: what.length });
    setResult('');
    setError('');
    setFresh(new Set());
    RecompileObjects(id, connId, refs(what), check)
      .then(
        (rep) => {
          setTried((t) => merged(t, rep.outcomes, check));
          if (!check) setFresh(new Set(rep.outcomes.map(keyOf)));
          setResult(summary(rep, check));
          if (!check) retry();
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      )
      .finally(() => {
        runId.current = '';
        setProgress(undefined);
      });
  };

  return { list, rows, fresh, progress, result, error, run, cancel };
}
