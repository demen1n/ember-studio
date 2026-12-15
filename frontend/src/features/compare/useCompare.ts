import { useCallback, useRef, useState } from 'react';

import { CancelCompare, CompareSchemas, CompareScript } from '../../wailsjs/go/api/App';
import { api, compare } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';

export type Status = 'source' | 'target' | 'differs' | 'same';

export const statusTitles: Record<Status, string> = {
  source: 'только в источнике',
  target: 'только в цели',
  differs: 'отличается',
  same: 'совпадает',
};

// kindTitles are the compared kinds, in the order of a report.
export const kindTitles: [string, string][] = [
  ['domain', 'Домены'],
  ['table', 'Таблицы'],
  ['index', 'Индексы'],
  ['view', 'Представления'],
  ['procedure', 'Процедуры'],
  ['function', 'Функции'],
  ['package', 'Пакеты'],
  ['trigger', 'Триггеры'],
  ['generator', 'Генераторы'],
  ['exception', 'Исключения'],
  ['role', 'Роли'],
  ['grant', 'Права'],
];

export interface CompareOptions {
  kinds: string[];
  ignorePositions: boolean;
  descriptions: boolean;
  safeTypes: boolean;
}

export const defaultCompareOptions: CompareOptions = {
  // Privileges on demand: databases often differ in users on purpose.
  kinds: kindTitles.map(([k]) => k).filter((k) => k !== 'grant'),
  ignorePositions: false,
  descriptions: false,
  safeTypes: false,
};

const sourceOf = (connId: string, file?: ScriptSource) =>
  api.CompareSource.createFrom(file ? { connId: '', script: file.text } : { connId, script: '' });

const newId = () => `c${crypto.randomUUID().slice(0, 8)}`;

// ScriptSource is a script file that serves as the source.
export interface ScriptSource {
  name: string;
  text: string;
}

// useCompare runs comparisons of a source, a connection or a script, with a
// target connection.
export function useCompare(connId: string, file?: ScriptSource) {
  const [report, setReport] = useState<api.CompareReport>();
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const [took, setTook] = useState(0);
  const runId = useRef('');

  const run = useCallback(
    (targetId: string, o: CompareOptions) => {
      const id = newId();
      runId.current = id;
      setRunning(true);
      setError('');
      const started = performance.now();
      CompareSchemas(id, sourceOf(connId, file), targetId, compare.Options.createFrom(o))
        .then(
          (r) => {
            if (runId.current !== id) return;
            setReport(r);
            setTook(performance.now() - started);
          },
          (e: unknown) => {
            if (runId.current === id) setError(errorText(e));
          },
        )
        .finally(() => {
          if (runId.current === id) setRunning(false);
        });
    },
    [connId, file],
  );

  // script builds the sync script of the target; undefined when it failed
  // or was cancelled.
  const script = useCallback(
    async (targetId: string, o: CompareOptions): Promise<api.SyncScript | undefined> => {
      const id = newId();
      runId.current = id;
      setRunning(true);
      setError('');
      try {
        return await CompareScript(
          id,
          sourceOf(connId, file),
          targetId,
          compare.Options.createFrom(o),
        );
      } catch (e: unknown) {
        if (runId.current === id) setError(errorText(e));
        return undefined;
      } finally {
        if (runId.current === id) setRunning(false);
      }
    },
    [connId, file],
  );

  const cancel = useCallback(() => {
    if (runId.current !== '') void CancelCompare(runId.current);
  }, []);

  // reset forgets the report: it is of another source.
  const reset = useCallback(() => {
    setReport(undefined);
    setError('');
  }, []);

  return { report, running, error, took, run, script, cancel, reset, setError };
}
