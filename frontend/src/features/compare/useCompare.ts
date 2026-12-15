import { useCallback, useRef, useState } from 'react';

import { CancelCompare, CompareSchemas, CompareScript } from '../../wailsjs/go/api/App';
import { type api, compare } from '../../wailsjs/go/models';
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

const newId = () => `c${crypto.randomUUID().slice(0, 8)}`;

// useCompare runs comparisons of a source connection with a target.
export function useCompare(sourceId: string) {
  const [report, setReport] = useState<compare.Report>();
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
      CompareSchemas(id, sourceId, targetId, compare.Options.createFrom(o))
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
    [sourceId],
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
        return await CompareScript(id, sourceId, targetId, compare.Options.createFrom(o));
      } catch (e: unknown) {
        if (runId.current === id) setError(errorText(e));
        return undefined;
      } finally {
        if (runId.current === id) setRunning(false);
      }
    },
    [sourceId],
  );

  const cancel = useCallback(() => {
    if (runId.current !== '') void CancelCompare(runId.current);
  }, []);

  return { report, running, error, took, run, script, cancel };
}
