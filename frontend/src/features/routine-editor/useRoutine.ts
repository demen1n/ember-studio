import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';

import {
  CheckRoutine,
  CompileRoutine,
  HistoryPlan,
  JoinTrigger,
  NewRoutine,
  OpenRoutine,
  ReplacedRoutine,
  SplitTrigger,
} from '../../wailsjs/go/api/App';
import { type api, type history, meta } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { useRefresh } from '../../shared/useRefresh';
import { getSettings, type TriggerView, updateSettings } from '../../app/settings';
import type { RoutineEdit } from '../workspace/useDocs';
import { restored, toEdit } from './edit';
import { isDirty, type Source, viewOf } from './source';

export interface CompileError {
  part: number;
  offset: number; // UTF-16 offset in the part, -1 if none
  message: string;
}

// Review is the diff shown before a compile.
export interface Review {
  server?: meta.Routine; // undefined when the object was dropped
  changed: boolean; // changed on the server since it was opened
  replaces?: meta.Routine; // another object with the name in the text: it would be lost
  plan?: api.HistoryPlan; // how the version will be kept; undefined if it could not be read
}

interface Status {
  kind: 'ok' | 'warn' | 'error';
  text: string;
}

// compiledStatus tells about a compile, and where its version went if the
// database did not take it.
function compiledStatus({ saved, reason }: api.HistoryResult): Status {
  if (saved === 'database') return { kind: 'ok', text: 'Скомпилировано' };
  const where =
    saved === 'local'
      ? 'версия записана только на этом компьютере'
      : 'версия не записана ни в базу, ни на этом компьютере';
  return { kind: 'warn', text: `Скомпилировано, но ${where}: ${reason}` };
}

// useRoutine keeps the edited source of a procedure, function, package or
// trigger and compiles it. name is '' for a new object.
export interface RoutineEvents {
  onRenamed: (name: string) => void;
  onCompiled: () => void;
  onError: (e: CompileError) => void;
}

// edit is a source edited before, to go on with.
export function useRoutine(
  connId: string,
  kind: string,
  name: string,
  events: RoutineEvents,
  edit?: RoutineEdit,
) {
  const [base, setBase] = useState<meta.Routine>();
  const [parts, setParts] = useState<string[]>([]);
  const [form, setForm] = useState<meta.TriggerForm>();
  const [loadError, setLoadError] = useState('');
  const { round, retry } = useRefresh(connId, loadError !== ''); // only until it is open
  const [status, setStatus] = useState<Status>();
  const [review, setReview] = useState<Review>();
  const [busy, setBusy] = useState(false);
  const [compiles, setCompiles] = useState(0); // each adds a version

  // How a trigger is shown; other kinds have one view.
  const [view, setView] = useState<TriggerView>(() => getSettings().triggerView);

  const take = useCallback((r: meta.Routine, as: TriggerView) => {
    const v = viewOf(r, as);
    setBase(r);
    setParts(v.parts);
    setForm(v.form);
  }, []);

  // What is on the screen now: a compile takes a while, and typing goes on.
  const latest = useRef<Source>({ parts: [] });
  useLayoutEffect(() => {
    latest.current = { parts, form };
  }, [parts, form]);
  const held = useRef<string>(undefined); // the object in the editor

  useEffect(() => {
    if (held.current !== undefined && held.current === name) return; // compiled under a new name
    const load = name ? OpenRoutine(connId, kind, name) : NewRoutine(kind);
    load.then(
      (r) => {
        setLoadError('');
        const first = held.current === undefined;
        held.current = name;
        const back = first ? edit && restored(r, edit) : undefined;
        const as = back?.view ?? getSettings().triggerView;
        setView(as);
        take(back?.base ?? r, as);
        if (!back) return;
        setParts(back.source.parts);
        setForm(back.source.form);
        setStatus({ kind: 'warn', text: back.note });
      },
      (e: unknown) => {
        setLoadError(errorText(e));
      },
    );
  }, [connId, kind, name, take, round, edit]);

  const saved = useMemo(() => base && viewOf(base, view), [base, view]);
  const dirty = useMemo(
    () => !!base && !!saved && (!base.name || isDirty(saved, { parts, form })),
    [base, saved, parts, form],
  );

  // edited is what a restart should bring back.
  const edited = useMemo(
    () =>
      !base || !saved
        ? ('loading' as const)
        : isDirty(saved, { parts, form })
          ? toEdit(base, { parts, form })
          : undefined,
    [base, saved, parts, form],
  );

  const setPart = useCallback((i: number, sql: string) => {
    setParts((list) => list.map((p, j) => (j === i ? sql : p)));
  }, []);

  const fail = (e: unknown) => {
    setStatus({ kind: 'error', text: errorText(e) });
  };

  const warn = useCallback((text: string) => {
    setStatus({ kind: 'warn', text });
  }, []);

  // source is what a compile sends.
  const source = useMemo(
    () =>
      base &&
      meta.Routine.createFrom({
        kind: base.kind,
        name: base.name,
        stamp: base.stamp,
        readOnly: base.readOnly,
        parts: base.parts.map((p, i) => ({ title: p.title, sql: parts[i] })),
        trigger: form,
      }),
    [base, parts, form],
  );

  const compileNow = useCallback(
    (createHistory: boolean) => {
      if (!source) return;
      setReview(undefined);
      setBusy(true);
      CompileRoutine(connId, source, createHistory)
        .then((res) => {
          if (res.error) {
            setStatus({ kind: 'error', text: res.error.message });
            events.onError({
              part: res.part,
              offset: res.error.offset,
              message: res.error.message,
            });
            return;
          }
          if (res.routine) {
            held.current = res.routine.name;
            const now = latest.current;
            const typed = isDirty({ parts, form }, now);
            take(res.routine, view);
            setStatus(compiledStatus(res.history));
            if (typed) {
              setParts(now.parts);
              setForm(now.form);
              setStatus({
                kind: 'warn',
                text: `${compiledStatus(res.history).text}. Набранное за это время осталось в редакторе`,
              });
            }
            setCompiles((n) => n + 1);
            events.onCompiled();
            if (res.routine.name !== name) events.onRenamed(res.routine.name);
          }
        }, fail)
        .finally(() => {
          setBusy(false);
        });
    },
    [source, parts, form, view, connId, name, events, take],
  );

  // startCompile shows the diff with the server version first; a new
  // object compiles at once, unless the history table is to be created or
  // its name is in use: then the object that would be replaced is shown.
  const startCompile = useCallback(() => {
    if (!base || !source || busy || base.readOnly) return;
    setBusy(true);
    const plan = HistoryPlan(connId).catch(() => undefined); // not a reason to stop a compile
    Promise.all([
      CheckRoutine(connId, kind, base.name, base.stamp),
      plan,
      ReplacedRoutine(connId, source),
    ])
      .then(
        ([c, p, replaces]: [
          api.RoutineCheck,
          api.HistoryPlan | undefined,
          meta.Routine | null,
        ]) => {
          setBusy(false);
          if (replaces) {
            setReview({ changed: false, replaces, plan: p });
            return;
          }
          if (!base.name) {
            if (p?.create) setReview({ changed: false, plan: p });
            else compileNow(false);
            return;
          }
          setReview({ changed: c.changed, server: c.changed ? c.server : base, plan: p });
        },
      )
      .catch((e: unknown) => {
        setBusy(false);
        fail(e);
      });
  }, [base, source, busy, compileNow, connId, kind]);

  // switchView shows a trigger the other way, with its edits, and keeps the
  // choice for the next ones. Text that the form cannot hold stays text.
  const switchView = (to: TriggerView) => {
    if (!base || to === view || busy) return;
    const show = (nextParts: string[], nextForm?: meta.TriggerForm) => {
      setView(to);
      setParts(nextParts);
      setForm(nextForm);
      setStatus(undefined);
      updateSettings({ triggerView: to });
    };
    if (saved && !isDirty(saved, { parts, form })) {
      const v = viewOf(base, to);
      show(v.parts, v.form);
      return;
    }
    setBusy(true);
    const next =
      to === 'form'
        ? SplitTrigger(parts[0] ?? '').then((s) => {
            show([s.sql], s.trigger && meta.TriggerForm.createFrom(s.trigger));
          })
        : JoinTrigger(meta.TriggerForm.createFrom(form), parts[0] ?? '').then((text) => {
            show([text]);
          });
    next.catch(fail).finally(() => {
      setBusy(false);
    });
  };

  return {
    base,
    parts,
    form,
    view,
    switchView,
    setForm,
    setPart,
    dirty,
    edited,
    loadError,
    retry,
    status,
    review,
    busy,
    compiles,
    startCompile,
    compile: () => {
      compileNow(review?.plan?.create ?? false);
    },
    // partDirty tells whether taking a version of a part would lose edits.
    partDirty: (i: number) =>
      !!saved &&
      (saved.parts[i] !== parts[i] ||
        isDirty({ parts: [], form: saved.form }, { parts: [], form })),
    // takeVersion puts a version of the history into the editor.
    takeVersion: (i: number, v: history.Source) => {
      const asText = !!v.text && view === 'text';
      setPart(i, asText ? (v.text ?? '') : v.sql);
      if (v.trigger && !asText) setForm(meta.TriggerForm.createFrom(v.trigger));
      setStatus({ kind: 'ok', text: 'Версия взята в редактор, на сервере ничего не изменилось' });
    },
    warn,
    cancelReview: () => {
      setReview(undefined);
    },
    // takeServer drops the edits for the server version.
    takeServer: (r: meta.Routine) => {
      take(r, view);
      setReview(undefined);
      setStatus(undefined);
    },
  };
}
