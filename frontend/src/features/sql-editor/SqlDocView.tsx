import { type KeyboardEvent, useCallback, useEffect, useMemo, useRef, useState } from 'react';

import type { ScriptDone, ScriptEvent } from '../script-runner/events';
import { ScriptProgressView } from '../script-runner/ScriptProgressView';
import { SummaryDialog } from '../script-runner/SummaryDialog';
import { useScriptRun } from '../script-runner/useScriptRun';
import type { SqlDoc } from '../workspace/useDocs';
import { HistoryView } from './HistoryView';
import { clearMarkers, markError, selectRange } from './markers';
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
  prod: boolean;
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
  prod,
  doc,
  onText,
  onTx,
  onAutorunDone,
  onOpenObject,
}: SqlDocViewProps) {
  const editor = useRef<CodeEditor>(undefined);
  const [ask, setAsk] = useState<ParamsRequest>();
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
  const scriptEvents = useMemo(
    () => ({
      onDone: (_d: ScriptDone, first?: ScriptEvent) => {
        const ed = editor.current;
        if (ed && first?.error && first.error.offset >= 0) {
          markError(ed, first.error.offset, first.error.message);
        }
      },
    }),
    [],
  );
  const script = useScriptRun(connId, prod, scriptEvents);
  const runScript = useCallback(() => {
    const ed = editor.current;
    if (!ed) return;
    clearMarkers(ed);
    setTab('script');
    script.run(ed.getValue(), { continueOnError: false, autoDDL: true });
  }, [script]);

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

  // Ctrl+Alt+C and Ctrl+Alt+R end the transaction, as in IBExpert, from
  // the editor or the result. e.code: the same key in any keyboard layout.
  const txKeys = (e: KeyboardEvent<HTMLDivElement>) => {
    if (!e.ctrlKey || !e.altKey || e.shiftKey || e.metaKey) return;
    const commit = e.code === 'KeyC';
    if (!commit && e.code !== 'KeyR') return;
    e.preventDefault();
    e.stopPropagation();
    if (runner.tx.active && !runner.running) {
      void runner.endTx(commit);
    }
  };

  return (
    <div className="sql-doc" onKeyDown={txKeys}>
      <SqlToolbar
        running={runner.running}
        tx={runner.tx}
        canExport={canExport}
        historyOpen={tab === 'history'}
        onRun={() => {
          run();
        }}
        onRunScript={runScript}
        scriptRunning={script.running}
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
          setTab(tab === 'history' ? 'result' : 'history');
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
              onRunScript={runScript}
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
            prod={prod}
            lastSql={runner.lastSql}
            again={runner.again}
            onTx={runner.setTx}
            script={
              <ScriptProgressView
                plan={script.plan}
                events={script.events}
                running={script.running}
                done={script.done}
                error={script.error}
                onCancel={script.cancel}
                onSelect={(start, end) => {
                  if (editor.current) selectRange(editor.current, start, end);
                }}
              />
            }
            history={
              <HistoryView
                profileId={profileId}
                revision={runs}
                onPick={insert}
                onPlan={(sql) => {
                  setTab('plan');
                  void plan.load(sql, plan.detailed);
                }}
              />
            }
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
      </div>
      {script.confirm && (
        <SummaryDialog
          plan={script.confirm.plan}
          onRun={script.confirm.start}
          onCancel={script.dismissConfirm}
        />
      )}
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
