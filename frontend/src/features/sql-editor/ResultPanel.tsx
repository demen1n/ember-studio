import { Tabs } from '../../shared/Tabs';
import { useCallback, useState, type ReactNode } from 'react';

import { ResultSource } from '../../wailsjs/go/api/App';
import type { api, query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { Splitter } from '../../shared/Splitter';
import { useStoredSize } from '../../shared/useStoredSize';
import { EditableResult } from '../data-editor/EditableResult';
import type { BlobRef, FileRef } from '../results/blob';
import { CellDialog, type CellTarget } from '../results/CellDialog';
import { QueryGrid } from '../results/QueryGrid';
import type { Page } from '../results/useResultBuffer';
import { type Summary, summaryLine } from './summary';
import { ErrorView } from './ErrorView';
import { RunningNote } from './RunningNote';
import type { RunError, ShownResult } from './useSqlRunner';
import { Icon } from '../../shared/Icon';

interface ResultPanelProps {
  connId: string;
  docId: string;
  result?: ShownResult;
  summary?: Summary; // of result
  error?: RunError;
  onShowError: (offset: number) => void;
  note: { text: string; failed: boolean };
  running: boolean;
  cancelling: boolean;
  fetch: (n: number) => Promise<{ rows: unknown[][]; more: boolean }>;
  tab: ResultTab;
  onTab: (tab: ResultTab) => void;
  onExport?: (format: 'csv' | 'xlsx') => void; // undefined: nothing to export
  plan: ReactNode;
  analysis: ReactNode;
  script: ReactNode;
  history: ReactNode;
  prod: boolean;
  lastSql: string;
  connName: string;
  again: () => Promise<api.ExecResult>;
  onTx: (tx: query.TxState) => void;
}

export type ResultTab = 'result' | 'plan' | 'analysis' | 'script' | 'history';

const sections = ['result', 'plan', 'analysis', 'script', 'history'] as const;
const tabTitles: Record<ResultTab, string> = {
  result: 'Результат',
  plan: 'План',
  analysis: 'Анализ',
  script: 'Скрипт',
  history: 'История',
};

export function ResultPanel({
  connId,
  docId,
  result,
  summary,
  error,
  onShowError,
  note,
  running,
  cancelling,
  fetch,
  tab,
  onTab,
  onExport,
  plan,
  analysis,
  script,
  history,
  prod,
  lastSql,
  connName,
  again,
  onTx,
}: ResultPanelProps) {
  const [editing, setEditing] = useState<{ key: number; src: api.DataSource }>();
  const edit = editing && result && editing.key === result.key ? editing : undefined;
  const [blob, setBlob] = useState<CellTarget>();
  const [gridError, setGridError] = useState('');

  const names = result?.columns;
  const onBlob = useCallback(
    (row: number, col: number, value: BlobRef | FileRef) => {
      const title = `${names?.[col]?.name ?? ''}, строка ${String(row + 1)}`;
      setBlob({ row, col, title, value });
    },
    [names],
  );
  const pageFetch = useCallback(
    async (n: number): Promise<Page> => {
      const p = await fetch(n);
      return { rows: p.rows, more: p.more };
    },
    [fetch],
  );

  const [height, setHeight] = useStoredSize('result', 340, 80, 2000);
  const rows = !error && result !== undefined && result.columns.length > 0;
  const grid = rows && !edit;

  const status = (
    <>
      {running && <RunningNote cancelling={cancelling} />}
      {!running && summary && !error && <span className="stats">{summaryLine(summary)}</span>}
      {note.text && (
        <span
          className={`message${note.failed ? ' failed' : ''}`}
          role={note.failed ? 'alert' : undefined}
          title={note.text}
        >
          {note.text}
        </span>
      )}
      {gridError && (
        <span className="message failed" role="alert" title={gridError}>
          {gridError}
        </span>
      )}
    </>
  );

  const startEdit = () => {
    if (!result) return;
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
  };

  return (
    <>
      <Splitter size={height} onResize={setHeight} horizontal after />
      <div className="result-panel" style={{ height }}>
        <Tabs
          className="result-head"
          label="Результат запроса"
          items={sections.map((t) => ({ id: t, label: tabTitles[t] }))}
          active={tab}
          onChange={onTab}
        >
          <span className="grow" />
          {tab === 'result' && (
            <>
              <button
                type="button"
                className="result-action"
                disabled={!grid || running}
                title="Править строки результата (SELECT из одной таблицы с первичным ключом)"
                onClick={startEdit}
              >
                <Icon name="edit" />
                Править
              </button>
              {(['csv', 'xlsx'] as const).map((f) => (
                <button
                  key={f}
                  type="button"
                  className="result-action"
                  disabled={!onExport}
                  title={`Сохранить все строки результата в ${f.toUpperCase()}. SELECT выполняется заново; фильтр и порядок строк в таблице не учитываются`}
                  onClick={() => onExport?.(f)}
                >
                  {f.toUpperCase()}
                </button>
              ))}
            </>
          )}
        </Tabs>
        <div className="result-body" hidden={tab !== 'result'}>
          {!error && !result && (
            <div className="result-hint muted">
              <span>
                <kbd>F9</kbd> выполнить оператор под курсором или выделение
              </span>
              <span>
                <kbd>Ctrl+F9</kbd> показать план, не выполняя
              </span>
              <span>
                <kbd>Ctrl+Shift+Enter</kbd> выполнить весь текст как скрипт
              </span>
            </div>
          )}
          {error && <ErrorView error={error} onShow={onShowError} />}
          {!error && result && !rows && summary && (
            <div className="result-summary" role="status">
              <strong>{summary.title}</strong>
              <span>Время: {summary.time}</span>
              {summary.detail && <span className="muted">{summary.detail}</span>}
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
          {grid && (
            <QueryGrid
              key={result.key}
              columns={result.columns}
              first={{ rows: result.rows, more: result.more }}
              fetch={pageFetch}
              onBlob={onBlob}
              onError={setGridError}
              source={`${connName}: ${lastSql.replace(/\s+/g, ' ').slice(0, 120)}`}
              status={status}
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
        {!(grid && tab === 'result') && <div className="status-line">{status}</div>}
        {blob && (
          <CellDialog
            connId={connId}
            docId={docId}
            target={blob}
            onClose={() => {
              setBlob(undefined);
            }}
          />
        )}
      </div>
    </>
  );
}
