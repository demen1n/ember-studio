import { useCallback, useEffect, useRef, useState } from 'react';

import type { SqlDoc } from '../workspace/useDocs';
import { HistoryPanel } from './HistoryPanel';
import { ParamsDialog } from './ParamsDialog';
import { ResultPanel } from './ResultPanel';
import { SqlEditor, type CodeEditor } from './SqlEditor';
import { SqlToolbar } from './SqlToolbar';
import { useSqlRunner, type AskParams, type ParamValues, type TxView } from './useSqlRunner';

interface SqlDocViewProps {
  connId: string;
  profileId: string;
  doc: SqlDoc;
  onText: (id: string, text: string) => void;
  onTx: (id: string, tx: TxView) => void;
  onAutorunDone: (id: string) => void;
}

interface ParamsRequest {
  names: string[];
  initial: ParamValues;
  resolve: (v: ParamValues | null) => void;
}

export function SqlDocView({
  connId,
  profileId,
  doc,
  onText,
  onTx,
  onAutorunDone,
}: SqlDocViewProps) {
  const editor = useRef<CodeEditor>(undefined);
  const [ask, setAsk] = useState<ParamsRequest>();
  const [historyOpen, setHistoryOpen] = useState(false);
  const [runs, setRuns] = useState(0);
  const reportTx = useCallback(
    (tx: TxView) => {
      onTx(doc.id, tx);
    },
    [doc.id, onTx],
  );
  const runner = useSqlRunner(connId, doc.id, reportTx);

  const askParams = useCallback<AskParams>(
    (names, initial) =>
      new Promise((resolve) => {
        setAsk({ names, initial, resolve });
      }),
    [],
  );

  const { run: runWith } = runner;
  const run = useCallback(
    (ed: CodeEditor | undefined = editor.current) => {
      if (!ed) {
        return;
      }
      void runWith(ed, askParams).finally(() => {
        setRuns((n) => n + 1);
      });
    },
    [runWith, askParams],
  );

  // "Open data" tabs run their query once the editor is ready.
  const [mounted, setMounted] = useState(false);
  useEffect(() => {
    if (mounted && doc.autorun) {
      onAutorunDone(doc.id);
      run();
    }
  }, [mounted, doc.autorun, doc.id, onAutorunDone, run]);

  const insert = (sql: string) => {
    const ed = editor.current;
    const sel = ed?.getSelection();
    if (!ed || !sel) {
      return;
    }
    ed.executeEdits('history', [{ range: sel, text: sql, forceMoveMarkers: true }]);
    ed.focus();
  };

  const canExport =
    runner.result !== undefined && ['SELECT', 'WITH'].includes(runner.result.verb) && !runner.error;

  return (
    <div className="sql-doc">
      <SqlToolbar
        running={runner.running}
        tx={runner.tx}
        canExport={canExport}
        historyOpen={historyOpen}
        onRun={() => {
          run();
        }}
        onCancel={runner.cancel}
        onCommit={() => {
          void runner.endTx(true);
        }}
        onRollback={() => {
          void runner.endTx(false);
        }}
        onExport={(f) => {
          void runner.exportAs(f);
        }}
        onHistory={() => {
          setHistoryOpen((v) => !v);
        }}
      />
      <div className="sql-doc-body">
        <div className="sql-doc-main">
          <div className="sql-doc-editor">
            <SqlEditor
              value={doc.text}
              onChange={(t) => {
                onText(doc.id, t);
              }}
              onRun={run}
              onMount={(ed) => {
                editor.current = ed;
                setMounted(true);
              }}
            />
          </div>
          <ResultPanel
            connId={connId}
            docId={doc.id}
            result={runner.result}
            error={runner.error}
            message={runner.message}
            running={runner.running}
            fetch={runner.fetch}
          />
        </div>
        {historyOpen && <HistoryPanel profileId={profileId} revision={runs} onPick={insert} />}
      </div>
      {ask && (
        <ParamsDialog
          names={ask.names}
          initial={ask.initial}
          onSubmit={(v) => {
            setAsk(undefined);
            ask.resolve(v);
          }}
          onCancel={() => {
            setAsk(undefined);
            ask.resolve(null);
          }}
        />
      )}
    </div>
  );
}
