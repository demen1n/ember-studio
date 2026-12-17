import { useCallback, useState, type ReactNode } from 'react';

import { ResultSource } from '../../wailsjs/go/api/App';
import type { api, query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { EditableResult } from '../data-editor/EditableResult';
import { BlobViewer } from '../results/BlobViewer';
import type { BlobRef } from '../results/blob';
import { QueryGrid } from '../results/QueryGrid';
import type { Page } from '../results/useResultBuffer';
import { statsSummary } from './stats';
import type { ShownResult } from './useSqlRunner';
import { Icon } from '../../shared/Icon';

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
  analysis: ReactNode;
  script: ReactNode;
  history: ReactNode;
  prod: boolean;
  lastSql: string;
  again: () => Promise<api.ExecResult>;
  onTx: (tx: query.TxState) => void;
}

export type ResultTab = 'result' | 'plan' | 'analysis' | 'script' | 'history';

const tabTitles: Record<ResultTab, string> = {
  result: 'Результат',
  plan: 'План',
  analysis: 'Анализ',
  script: 'Скрипт',
  history: 'История',
};

function summary(r: ShownResult): string {
  const stats = statsSummary(r.stats);
  const time = `${String(r.elapsedMs)} мс${stats ? ` · ${stats}` : ''}`;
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
  analysis,
  script,
  history,
  prod,
  lastSql,
  again,
  onTx,
}: ResultPanelProps) {
  const [editing, setEditing] = useState<{ key: number; src: api.DataSource }>();
  const edit = editing && result && editing.key === result.key ? editing : undefined;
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
        {(['result', 'plan', 'analysis', 'script', 'history'] as const).map((t) => (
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
        {!error && edit && (
          <EditableResult
            connId={connId}
            docId={docId}
            prod={prod}
            src={edit.src}
            execute={again}
            onTx={onTx}
            onClose={() => {
              setEditing(undefined);
            }}
          />
        )}
        {!error && !edit && result && result.columns.length > 0 && (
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
      <div className="result-body" hidden={tab !== 'analysis'}>
        {analysis}
      </div>
      <div className="result-body" hidden={tab !== 'script'}>
        {script}
      </div>
      <div className="result-body" hidden={tab !== 'history'}>
        {history}
      </div>
      <div className="status-line">
        {running && 'Выполняется…'}
        {!running && result && !error && summary(result)}
        {!running && result && !error && !edit && result.columns.length > 0 && (
          <button
            type="button"
            className="link"
            title="Править строки результата (SELECT из одной таблицы с первичным ключом)"
            onClick={() => {
              setGridError('');
              const key = result.key;
              ResultSource(connId, lastSql).then(
                (src) => {
                  if (src.readOnly) setGridError(`правка недоступна: ${src.readOnly}`);
                  else setEditing({ key, src });
                },
                (e: unknown) => {
                  setGridError(errorText(e));
                },
              );
            }}
          >
            <Icon name="edit" size={14} />
            править
          </button>
        )}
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
