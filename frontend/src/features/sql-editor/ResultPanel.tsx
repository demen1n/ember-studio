import { useCallback, useState, type ReactNode } from 'react';

import type { api } from '../../wailsjs/go/models';
import { BlobViewer } from '../results/BlobViewer';
import type { BlobRef } from '../results/blob';
import { QueryGrid } from '../results/QueryGrid';
import type { Page } from '../results/useResultBuffer';
import type { ShownResult } from './useSqlRunner';

interface ResultPanelProps {
  connId: string;
  docId: string;
  result?: ShownResult;
  error?: api.SQLError;
  message: string;
  running: boolean;
  fetch: (n: number) => Promise<{ rows: unknown[][]; more: boolean }>;
  tab: ResultTab;
  onTab: (tab: ResultTab) => void;
  plan: ReactNode;
  script: ReactNode;
}

export type ResultTab = 'result' | 'plan' | 'script';

const tabTitles: Record<ResultTab, string> = {
  result: 'Результат',
  plan: 'План',
  script: 'Скрипт',
};

function summary(r: ShownResult): string {
  const time = `${String(r.elapsedMs)} мс`;
  if (r.columns.length > 0) {
    return `${r.verb} · ${time}`;
  }
  if (r.affected >= 0) {
    return `${r.verb} · строк затронуто: ${String(r.affected)} · ${time}`;
  }
  return `${r.verb} выполнен · ${time}`;
}

export function ResultPanel({
  connId,
  docId,
  result,
  error,
  message,
  running,
  fetch,
  tab,
  onTab,
  plan,
  script,
}: ResultPanelProps) {
  const [blob, setBlob] = useState<{ row: number; col: number; ref: BlobRef }>();
  const [gridError, setGridError] = useState('');

  const onBlob = useCallback((row: number, col: number, ref: BlobRef) => {
    setBlob({ row, col, ref });
  }, []);
  const pageFetch = useCallback(
    async (n: number): Promise<Page> => {
      const p = await fetch(n);
      return { rows: p.rows, more: p.more };
    },
    [fetch],
  );

  return (
    <div className="result-panel">
      <div className="sub-tabs">
        {(['result', 'plan', 'script'] as const).map((t) => (
          <button
            key={t}
            type="button"
            className={t === tab ? 'active' : ''}
            onClick={() => {
              onTab(t);
            }}
          >
            {tabTitles[t]}
          </button>
        ))}
      </div>
      <div className="result-body" hidden={tab !== 'result'}>
        {error && (
          <div className="sql-error">
            <div className="codes">
              SQLCODE {error.sqlCode} · GDSCODE {error.gdsCode} · SQLSTATE {error.sqlState}
            </div>
            <pre>{error.message}</pre>
          </div>
        )}
        {!error && result && result.columns.length > 0 && (
          <QueryGrid
            key={result.key}
            columns={result.columns}
            first={{ rows: result.rows, more: result.more }}
            fetch={pageFetch}
            onBlob={onBlob}
            onError={setGridError}
          />
        )}
      </div>
      <div className="result-body" hidden={tab !== 'plan'}>
        {plan}
      </div>
      <div className="result-body" hidden={tab !== 'script'}>
        {script}
      </div>
      <div className="status-line">
        {running && 'Выполняется…'}
        {!running && result && !error && summary(result)}
        {message && <span className="message">{message}</span>}
        {gridError && <span className="message">{gridError}</span>}
      </div>
      {blob && (
        <BlobViewer
          connId={connId}
          docId={docId}
          row={blob.row}
          col={blob.col}
          blob={blob.ref}
          onClose={() => {
            setBlob(undefined);
          }}
        />
      )}
    </div>
  );
}
