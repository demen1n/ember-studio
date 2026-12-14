import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import {
  AutoMapImport,
  CancelImport,
  ForgetImport,
  ImportSQL,
  ImportTarget,
  PasteImport,
  PickImportFile,
  PreviewImport,
  SaveImportReport,
  StartImport,
} from '../../wailsjs/go/api/App';
import { api, importer } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { errorText } from '../../shared/errors';
import type { ImportCounts, ImportDone, ImportProgress } from './events';
import {
  buildJob,
  defaultOptions,
  type FieldMap,
  type FileOpts,
  type LoadOptions,
  type Step,
} from './model';

const newRunId = () => `i${crypto.randomUUID().slice(0, 8)}`;

// Run is the state of the last load.
export interface Run {
  id: string;
  dryRun: boolean;
  running: boolean;
  counts: ImportCounts;
  done?: ImportDone;
  error: string;
  report: string; // where the report was saved
}

// useImport keeps the state of the import wizard of one table.
export function useImport(connId: string, table: string, onDirty: (dirty: boolean) => void) {
  const [step, setStep] = useState<Step>('file');
  const [target, setTarget] = useState<api.ImportTarget>();
  const [file, setFile] = useState<FileOpts>();
  const [preview, setPreview] = useState<importer.Preview>();
  const [error, setError] = useState('');
  const [map, setMap] = useState<FieldMap[]>([]);
  const [mappedFor, setMappedFor] = useState('');
  const [byName, setByNameState] = useState(true); // map fields to columns by name
  const [options, setOptionsState] = useState<LoadOptions>(defaultOptions);
  const [sql, setSql] = useState('');
  const [run, setRun] = useState<Run>();
  const runId = useRef('');
  const dirtyRef = useRef(onDirty);
  useEffect(() => {
    dirtyRef.current = onDirty;
  });

  useEffect(() => {
    ImportTarget(connId, table).then(
      (t) => {
        setTarget(t);
        setOptionsState((o) => ({ ...o, match: t.key }));
      },
      (e: unknown) => {
        setError(errorText(e));
      },
    );
  }, [connId, table]);

  useEffect(() => {
    const offProgress = EventsOn('import:progress', (p: ImportProgress) => {
      if (p.runId !== runId.current) return;
      setRun((r) => r && { ...r, counts: { read: p.read, loaded: p.loaded, failed: p.failed } });
    });
    const offDone = EventsOn('import:done', (d: ImportDone) => {
      if (d.runId !== runId.current) return;
      setRun((r) => r && { ...r, running: false, done: d, counts: d });
      dirtyRef.current(false);
    });
    return () => {
      offProgress();
      offDone();
    };
  }, []);

  const loadPreview = useCallback((o: FileOpts) => {
    setFile(o);
    setError('');
    PreviewImport(importer.FileOptions.createFrom(o)).then(
      (p) => {
        setPreview(p);
        const sheet = o.sheet === '' ? (p.sheets.at(0) ?? '') : o.sheet;
        // Guessed bounds become the file's own, for the user to change.
        const bounds = o.format === 'fixed' && !o.bounds ? p.bounds : o.bounds;
        if (sheet !== o.sheet || bounds !== o.bounds) setFile({ ...o, sheet, bounds });
      },
      (e: unknown) => {
        setPreview(undefined);
        setError(errorText(e));
      },
    );
  }, []);

  const pick = useCallback(() => {
    PickImportFile().then(
      (o) => {
        if (o.path !== '') loadPreview(o);
      },
      (e: unknown) => {
        setError(errorText(e));
      },
    );
  }, [loadPreview]);

  const paste = useCallback(() => {
    PasteImport().then(loadPreview, (e: unknown) => {
      setError(errorText(e));
    });
  }, [loadPreview]);

  const columns = useMemo(() => preview?.columns ?? [], [preview]);
  const columnsKey = columns.join('\u0000');

  const refreshSql = useCallback(
    (m: FieldMap[], o: LoadOptions) => {
      ImportSQL(connId, buildJob(table, m, o, false), columns.length).then(
        (s) => {
          setSql(s);
          setError('');
        },
        (e: unknown) => {
          setSql('');
          setError(errorText(e));
        },
      );
    },
    [connId, table, columns.length],
  );

  const goto = useCallback(
    (s: Step) => {
      setError('');
      setStep(s);
      if (s === 'map' && target && byName && mappedFor !== columnsKey) {
        AutoMapImport(columns, target.fields).then(
          (m) => {
            setMap(m);
            setMappedFor(columnsKey);
          },
          () => undefined,
        );
      }
      if (s === 'load') refreshSql(map, options);
    },
    [target, byName, mappedFor, columnsKey, columns, refreshSql, map, options],
  );

  // setByName turns mapping by name on (and maps) or off (and clears).
  const setByName = useCallback(
    (on: boolean) => {
      setByNameState(on);
      if (!target) return;
      setMappedFor(columnsKey);
      if (on) {
        AutoMapImport(columns, target.fields).then(setMap, () => undefined);
        return;
      }
      setMap(
        target.fields.map((f) => ({
          field: f.name,
          source: 'skip',
          column: 0,
          value: '',
          generator: '',
        })),
      );
    },
    [target, columns, columnsKey],
  );

  const setOptions = useCallback(
    (o: LoadOptions) => {
      setOptionsState(o);
      refreshSql(map, o);
    },
    [map, refreshSql],
  );

  const start = useCallback(
    (dryRun: boolean) => {
      if (!file) return;
      if (runId.current !== '') ForgetImport(connId, runId.current).catch(() => undefined);
      const id = newRunId();
      runId.current = id;
      setRun({
        id,
        dryRun,
        running: true,
        counts: { read: 0, loaded: 0, failed: 0 },
        error: '',
        report: '',
      });
      dirtyRef.current(true);
      StartImport(
        connId,
        id,
        importer.FileOptions.createFrom(file),
        buildJob(table, map, options, dryRun),
      ).catch((e: unknown) => {
        setRun((r) => r && { ...r, running: false, error: errorText(e) });
        dirtyRef.current(false);
      });
    },
    [connId, table, file, map, options],
  );

  const cancel = useCallback(() => {
    if (run?.running) CancelImport(connId, run.id).catch(() => undefined);
  }, [connId, run]);

  const saveReport = useCallback(() => {
    if (!run) return;
    SaveImportReport(connId, run.id).then(
      (path) => {
        if (path !== '') setRun((r) => r && { ...r, report: path });
      },
      (e: unknown) => {
        setRun((r) => r && { ...r, error: errorText(e) });
      },
    );
  }, [connId, run]);

  const closeRun = useCallback(() => {
    setRun(undefined);
  }, []);

  // The report of the last load goes when the tab closes.
  useEffect(
    () => () => {
      if (runId.current !== '') {
        CancelImport(connId, runId.current).catch(() => undefined);
        ForgetImport(connId, runId.current).catch(() => undefined);
      }
    },
    [connId],
  );

  return {
    step,
    goto,
    target,
    file,
    preview,
    columns,
    error,
    pick,
    paste,
    loadPreview,
    map,
    setMap,
    byName,
    setByName,
    options,
    setOptions,
    sql,
    run,
    start,
    cancel,
    saveReport,
    closeRun,
  };
}

export type ImportState = ReturnType<typeof useImport>;
