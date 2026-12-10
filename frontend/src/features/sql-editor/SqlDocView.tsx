import { useCallback, useEffect, useRef, useState } from 'react';

import type { SqlDoc } from '../workspace/useDocs';
import { HistoryPanel } from './HistoryPanel';
import { ParamsDialog } from './ParamsDialog';
import { PlanPanel } from './PlanPanel';
import { ResultPanel, type ResultTab } from './ResultPanel';
import { SqlEditor, type CodeEditor } from './SqlEditor';
import { SqlToolbar } from './SqlToolbar';
import { usePlan } from './usePlan';
import { useSqlRunner, type AskParams, type ParamValues, type TxView } from './useSqlRunner';

interface SqlDocViewProps {
  connId: string;
  profileId: string;
  doc: SqlDoc;
  onText: (id: string, text: string) => void;
  onTx: (id: string, tx: TxView) => void;
  onAutorunDone: (id: string) => void;
  onOpenObject: (kind: string, name: string) => void;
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
  onOpenObject,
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
  const plan = usePlan(connId, doc.id, runner.setTx);
  const [tab, setTab] = useState<ResultTab>('result');

  // The plan tab follows the last executed statement.
  const { view: planView, load: loadPlan, detailed } = plan;
  useEffect(() => {
    if (tab !== 'plan' || !runner.lastSql) {
      return;
    }
    if (planView?.sql === runner.lastSql && planView.detailed === detailed) {
      return;
    }
    void loadPlan(runner.lastSql, detailed);
  }, [tab, runner.lastSql, planView, detailed, loadPlan]);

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
        onPlan={() => {
          if (editor.current) {
            setTab('plan');
            void plan.atCursor(editor.current);
          }
        }}
        onHistory={() => {
          setHistoryOpen((v) => !v);
        }}
      />
      <div className="sql-doc-body">
        <div className="sql-doc-main">
          <div className="sql-doc-editor">
            <SqlEditor
              path={`${connId}/${doc.id}.sql`}
              connId={connId}
              onOpenObject={onOpenObject}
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
            tab={tab}
            onTab={setTab}
            plan={
              <PlanPanel
                view={plan.view}
                detailed={plan.detailed}
                onDetailed={(v) => {
                  plan.setDetailed(v);
                  if (plan.view?.sql) {
                    void plan.load(plan.view.sql, v);
                  }
                }}
              />
            }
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
