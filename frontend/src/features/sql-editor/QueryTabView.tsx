import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import type { ScriptDone, ScriptEvent } from '../script-runner/events';
import { ScriptProgressView } from '../script-runner/ScriptProgressView';
import { SummaryDialog } from '../script-runner/SummaryDialog';
import { useScriptRun } from '../script-runner/useScriptRun';
import { AnalysisPanel } from './AnalysisPanel';
import { EndTxDialog } from './EndTxDialog';
import { useTxKeys } from '../../shared/useTxKeys';
import type { api } from '../../wailsjs/go/models';
import { HistoryView } from './HistoryView';
import { clearMarkers, markError, selectRange, showLine } from './markers';
import { ParamsDialog } from './ParamsDialog';
import { PlanPanel } from './PlanPanel';
import type { QueryTab } from './queryTabs';
import { ResultPanel, type ResultTab } from './ResultPanel';
import { SqlEditor, type CodeEditor } from './SqlEditor';
import { SqlToolbar } from './SqlToolbar';
import { usePlan } from './usePlan';
import { useRunKeys } from './useRunKeys';
import { summarize } from './summary';
import {
  useSqlRunner,
  type AskParams,
  type ConfirmEnd,
  type ParamValues,
  type TxView,
} from './useSqlRunner';
import type { OpenObject } from '../workspace/goto';

interface QueryTabViewProps {
  connId: string;
  profileId: string;
  connName: string;
  prod: boolean;
  editorId: string;
  tab: QueryTab;
  active: boolean;
  visible: boolean; // the editor is the open tab of the open connection
  focusSeq: number;
  autorun: boolean;
  tx: TxView; // of the editor, shared by its tabs
  locked: boolean; // another tab of the editor is running
  queries: number; // query tabs of the editor
  onText: (tabId: string, text: string) => void;
  onTx: (tabId: string, tx: TxView) => void;
  onRunning: (tabId: string, running: boolean) => void;
  onAutorunDone: () => void;
  onOpenObject: OpenObject;
  onDebugBlock: (sql: string) => void; // steps through an EXECUTE BLOCK
}

interface ParamsRequest {
  names: string[];
  initial: ParamValues;
  hints: api.ParamHint[];
  resolve: (v: ParamValues | null) => void;
}

// QueryTabView is a query tab of an SQL editor: its text, result, plan and
// script run. Statements run in the editor transaction.
export function QueryTabView({
  connId,
  profileId,
  connName,
  prod,
  editorId,
  queries,
  tab: qtab,
  active,
  visible,
  focusSeq,
  autorun,
  tx,
  locked,
  onText,
  onTx,
  onRunning,
  onAutorunDone,
  onOpenObject,
  onDebugBlock,
}: QueryTabViewProps) {
  const root = useRef<HTMLDivElement>(null);
  const editor = useRef<CodeEditor>(undefined);
  const [ask, setAsk] = useState<ParamsRequest>();
  // asks to confirm the end of the transaction
  const [ending, setEnding] = useState<{ commit: boolean; answer: (yes: boolean) => void }>();
  const [runs, setRuns] = useState(0);
  const docId = `${editorId}/${qtab.id}`;
  const reportTx = useCallback(
    (t: TxView) => {
      onTx(qtab.id, t);
    },
    [qtab.id, onTx],
  );
  const runner = useSqlRunner(connId, docId, reportTx);
  const plan = usePlan(connId, docId, runner.setTx);
  const busy = runner.running || locked;

  useEffect(() => {
    onRunning(qtab.id, runner.running);
  }, [qtab.id, runner.running, onRunning]);

  // The transaction is shared by the tabs of the editor: when it ends, from
  // any tab, every tab drops its rows.
  const { clearData, closeCursor } = runner;
  const wasActive = useRef(tx.active);
  useEffect(() => {
    if (wasActive.current && !tx.active) {
      if (tx.keepRows) closeCursor();
      else clearData();
    }
    wasActive.current = tx.active;
  }, [tx.active, tx.keepRows, clearData, closeCursor]);

  // The text takes the focus when its tab opens or is clicked: the keys of
  // the tabs work at once. Until the editor is made the tab itself has it.
  useEffect(() => {
    if (active && visible) (editor.current ?? root.current)?.focus();
  }, [active, visible, focusSeq]);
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
  const script = useScriptRun(connId, docId, prod, scriptEvents);
  // A view started again after a crash shows the script that still runs.
  const [tab, setTab] = useState<ResultTab>(script.running ? 'script' : 'result');
  // ownTab is set while the tab was opened by a command and not by the user:
  // the next run goes back to the result.
  const ownTab = useRef(false);
  const showTab = (t: ResultTab) => {
    ownTab.current = false;
    setTab(t);
  };
  const runScript = useCallback(() => {
    const ed = editor.current;
    if (!ed) return;
    clearMarkers(ed);
    ownTab.current = true;
    setTab('script');
    script.run(ed.getValue(), { continueOnError: false, autoDDL: true });
  }, [script]);

  // The plan tab follows the last executed statement, once per run: a
  // statement prepared after it keeps its plan.
  const followed = useRef(0);
  const { view: planView, load: loadPlan, detailed } = plan;
  useEffect(() => {
    if (tab !== 'plan' || !runner.lastSql || followed.current === runs) {
      return;
    }
    followed.current = runs;
    if (planView?.sql === runner.lastSql && planView.detailed === detailed) {
      return;
    }
    void loadPlan(runner.lastSql, detailed);
  }, [tab, runs, runner.lastSql, planView, detailed, loadPlan]);

  const askParams = useCallback<AskParams>(
    (names, initial, hints) =>
      new Promise((resolve) => {
        setAsk({ names, initial, hints, resolve });
      }),
    [],
  );

  // confirmEnd asks when there are changes to commit or lose: for the buttons,
  // the keys and a COMMIT typed in the text.
  const { dirty } = tx;
  const confirmEnd = useCallback<ConfirmEnd>(
    (commit) =>
      dirty
        ? new Promise((resolve) => {
            setEnding({
              commit,
              answer: (yes) => {
                setEnding(undefined);
                resolve(yes);
              },
            });
          })
        : Promise.resolve(true),
    [dirty],
  );

  const { run: runWith } = runner;
  const run = useCallback(
    (ed: CodeEditor | undefined = editor.current) => {
      if (!ed || busy) {
        return;
      }
      if (ownTab.current) {
        ownTab.current = false;
        setTab('result');
      }
      void runWith(ed, askParams, confirmEnd).finally(() => {
        setRuns((n) => n + 1);
      });
    },
    [runWith, askParams, confirmEnd, busy],
  );

  const { atCursor } = plan;
  const prepare = useCallback(() => {
    if (!editor.current || busy) return;
    followed.current = runs;
    ownTab.current = true;
    setTab('plan');
    void atCursor(editor.current);
  }, [atCursor, busy, runs]);

  const debug = () => {
    if (!editor.current) return;
    void runner.planDebug(editor.current).then((sql) => {
      if (sql === undefined)
        showTab('result'); // says why
      else onDebugBlock(sql);
    });
  };

  // "Open data" tabs run their query once the editor is ready.
  const [mounted, setMounted] = useState(false);
  useEffect(() => {
    if (mounted && autorun) {
      onAutorunDone();
      run();
    }
  }, [mounted, autorun, onAutorunDone, run]);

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
    runner.result !== undefined && runner.result.columns.length > 0 && !runner.error;
  const summary = runner.result && summarize(runner.result, runner.analysis);

  const endTx = (commit: boolean) => {
    if (!tx.active || busy || ending) return;
    void confirmEnd(commit).then((yes) => (yes ? runner.endTx(commit) : undefined));
  };

  const dialog = ask !== undefined || script.confirm !== undefined || ending !== undefined;
  useRunKeys(root, active && !dialog, run, prepare);
  // Ctrl+Alt+C and Ctrl+Alt+R end the transaction wherever the focus is.
  useTxKeys(root, active && !dialog, (k) => {
    endTx(k === 'commit');
  });

  return (
    <div ref={root} tabIndex={-1} className="sql-doc">
      <SqlToolbar
        running={runner.running}
        cancelling={runner.cancelling}
        locked={locked}
        tx={tx}
        queries={queries}
        onRun={() => {
          run();
        }}
        onRunScript={runScript}
        scriptRunning={script.running}
        onCancel={runner.cancel}
        onCommit={() => {
          endTx(true);
        }}
        onRollback={() => {
          endTx(false);
        }}
        onPrepare={prepare}
        onDebug={debug}
      />
      <div className="sql-doc-body">
        <div className="sql-doc-main">
          <div className="sql-doc-editor">
            <SqlEditor
              path={`${connId}/${docId}.sql`}
              connId={connId}
              onOpenObject={onOpenObject}
              value={qtab.text}
              onChange={(t) => {
                onText(qtab.id, t);
              }}
              onRun={run}
              onPrepare={prepare}
              onRunScript={runScript}
              onMount={(ed) => {
                editor.current = ed;
                setMounted(true);
                if (active && visible) ed.focus();
              }}
            />
          </div>
          <ResultPanel
            connId={connId}
            docId={docId}
            result={runner.result}
            summary={summary}
            error={runner.error}
            onShowError={(at) => {
              if (editor.current) showLine(editor.current, at);
            }}
            note={runner.note}
            running={runner.running}
            cancelling={runner.cancelling}
            fetch={runner.fetch}
            tab={tab}
            onTab={showTab}
            onExport={
              canExport
                ? (f) => {
                    void runner.exportAs(f);
                  }
                : undefined
            }
            prod={prod}
            lastSql={runner.lastSql}
            connName={connName}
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
                  followed.current = runs;
                  showTab('plan');
                  void plan.load(sql, plan.detailed);
                }}
              />
            }
            analysis={<AnalysisPanel analysis={runner.analysis} more={runner.more} />}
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
      {ending && (
        <EndTxDialog
          commit={ending.commit}
          prod={prod}
          onConfirm={() => {
            ending.answer(true);
          }}
          onCancel={() => {
            ending.answer(false);
          }}
        />
      )}
      {ask && (
        <ParamsDialog
          names={ask.names}
          initial={ask.initial}
          hints={ask.hints}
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
