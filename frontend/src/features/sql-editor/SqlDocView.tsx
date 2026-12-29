import { useCallback, useEffect, useState } from 'react';
import { createPortal } from 'react-dom';

import { CloseDoc, Commit, Rollback } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';
import { report } from '../../shared/report';
import { runsIn } from '../script-runner/runs';
import { scriptRuns } from '../script-runner/scriptRuns';
import { StopScriptDialog } from '../script-runner/StopScriptDialog';
import { CloseTxDialog } from '../workspace/CloseTxDialog';
import type { SqlDoc } from '../workspace/useDocs';
import { QueryTabStrip } from './QueryTabStrip';
import { QueryTabView } from './QueryTabView';
import {
  addTab,
  closeTab,
  moveTab,
  type QueryTab,
  renameTab,
  selectTab,
  setTabText,
} from './queryTabs';
import { useQueryKeys } from './useQueryKeys';
import { noTx, type TxView } from './useSqlRunner';
import { type TxEnd, useTxChanged, useTxLost } from '../../shared/useTxLost';
import type { OpenObject } from '../workspace/goto';

const endText: Record<TxEnd, string> = {
  changes:
    'Связь с сервером прервалась. Незакоммиченные изменения этого редактора потеряны: сервер их откатил.',
  unknown:
    'Связь с сервером прервалась во время COMMIT. Неизвестно, сохранились ли изменения: проверьте данные, прежде чем повторять.',
  clean: 'Связь с сервером прервалась, транзакция закрыта. Изменений в ней не было.',
  idle: 'Транзакция без изменений завершена после 10 минут простоя.',
};

interface SqlDocViewProps {
  connId: string;
  profileId: string;
  connName: string;
  prod: boolean;
  doc: SqlDoc;
  tabSlot: HTMLElement | null; // place for the query tabs in the tab strip
  visible: boolean;
  focusSeq: number; // grows when the user picks the tab of the editor
  initialTx?: TxView; // of a view started again after a crash
  onPatch: (id: string, patch: (d: SqlDoc) => SqlDoc) => void;
  onTx: (id: string, tx: TxView) => void;
  onBusy: (id: string, busy: boolean) => void; // a statement of the editor runs
  onOpenObject: OpenObject;
  onDebugBlock: (sql: string) => void; // steps through an EXECUTE BLOCK
  onQueryClosed: (d: SqlDoc, tab: QueryTab) => void;
}

// SqlDocView is an SQL editor: query tabs that share one transaction. One
// statement runs at a time; the other tabs wait.
export function SqlDocView({
  connId,
  profileId,
  connName,
  prod,
  doc,
  tabSlot,
  visible,
  focusSeq,
  initialTx = noTx,
  onPatch,
  onTx,
  onBusy,
  onOpenObject,
  onDebugBlock,
  onQueryClosed,
}: SqlDocViewProps) {
  const [tx, setTxState] = useState<TxView>(initialTx);
  const [running, setRunning] = useState<Record<string, boolean>>({});
  const busyTab = Object.keys(running).find((k) => running[k]);
  const busy = busyTab !== undefined;
  useEffect(() => {
    onBusy(doc.id, busy);
  }, [doc.id, busy, onBusy]);
  // Tabs that ran statements in the open transaction: closing one asks.
  // After a crash it is not known which ones did: all of them ask.
  const [used, setUsed] = useState<Record<string, boolean>>(() =>
    initialTx.active ? Object.fromEntries(doc.tabs.map((t) => [t.id, true])) : {},
  );
  // asks how to end the transaction before a query, and also others, close
  const [asking, setAsking] = useState<{ id: string; also: string[] }>();
  const [stopping, setStopping] = useState<string>(); // asks to stop its script
  const [closeError, setCloseError] = useState('');
  const [picks, setPicks] = useState(0); // of query tabs: the text takes the focus again

  const [lost, setLost] = useState<TxEnd>(); // why the transaction ended by itself

  const setTx = useCallback(
    (tabId: string, t: TxView) => {
      setTxState(t);
      if (t.active) setLost(undefined);
      setUsed((m) => (t.active ? (m[tabId] ? m : { ...m, [tabId]: true }) : {}));
      onTx(doc.id, t);
    },
    [doc.id, onTx],
  );

  useTxLost(connId, doc.id, (why) => {
    setLost(why);
    setTxState({ ...noTx, keepRows: why === 'clean' || why === 'idle' });
    setUsed({});
    onTx(doc.id, noTx);
  });

  useTxChanged(connId, doc.id, () => {
    const t = { active: true, dirty: true };
    setTxState(t);
    onTx(doc.id, t);
  });

  const onRunning = useCallback((tabId: string, r: boolean) => {
    setRunning((m) => (Boolean(m[tabId]) === r ? m : { ...m, [tabId]: r }));
  }, []);

  const patch = useCallback(
    (fn: (d: SqlDoc) => SqlDoc) => {
      onPatch(doc.id, fn);
    },
    [doc.id, onPatch],
  );

  const onText = useCallback(
    (tabId: string, text: string) => {
      patch((d) => setTabText(d, tabId, text));
    },
    [patch],
  );

  const onAutorunDone = useCallback(() => {
    patch((d) => ({ ...d, autorun: false }));
  }, [patch]);

  // drop closes a tab and its result; the transaction stays with the editor.
  const drop = (tabId: string) => {
    const without = (m: Record<string, boolean>) =>
      Object.fromEntries(Object.entries(m).filter(([k]) => k !== tabId));
    CloseDoc(connId, `${doc.id}/${tabId}`, false).catch((e: unknown) => {
      report('close query', e);
    });
    scriptRuns.forget(`${doc.id}/${tabId}`);
    setRunning(without);
    setUsed(without);
    const tab = doc.tabs.find((t) => t.id === tabId);
    if (tab) onQueryClosed(doc, tab);
    patch((d) => closeTab(d, tabId));
  };

  // close asks first when the tab runs a script or worked in the open
  // transaction.
  const close = (tabId: string) => {
    if (doc.tabs.length === 1 || running[tabId]) return;
    if (runsIn(scriptRuns.running(), `${doc.id}/${tabId}`)) setStopping(tabId);
    else proceed(tabId);
  };
  const proceed = (tabId: string) => {
    if (tx.active && used[tabId]) {
      setAsking({ id: tabId, also: [] });
      return;
    }
    drop(tabId);
  };

  // endAndClose commits or rolls back the editor transaction, then closes.
  const endAndClose = (tabId: string, also: string[], commit: boolean) => {
    const id = `${doc.id}/${tabId}`;
    (commit ? Commit(connId, id) : Rollback(connId, id)).then(
      (t) => {
        setTx(tabId, t);
        setAsking(undefined);
        setCloseError('');
        [tabId, ...also].forEach(drop);
      },
      (e: unknown) => {
        setCloseError(errorText(e));
      },
    );
  };
  const stoppingTab = doc.tabs.find((t) => t.id === stopping);
  const askingTab = doc.tabs.find((t) => t.id === asking?.id);

  // closeOthers leaves one query. Those that run stay; when the rest worked in
  // the open transaction, one question ends it for all of them.
  const closeOthers = (tabId: string) => {
    const others = doc.tabs
      .map((t) => t.id)
      .filter((id) => id !== tabId && !running[id])
      .filter((id) => !runsIn(scriptRuns.running(), `${doc.id}/${id}`));
    const inTx = others.filter((id) => tx.active && used[id]);
    for (const id of others) if (!inTx.includes(id)) drop(id);
    const [first, ...also] = inTx;
    if (first !== undefined) setAsking({ id: first, also });
  };

  useQueryKeys(visible, {
    add: () => {
      patch(addTab);
    },
    close:
      doc.tabs.length > 1
        ? () => {
            close(doc.activeTab);
          }
        : undefined, // the workspace closes the editor
  });

  return (
    <div className="sql-editor-doc">
      {tabSlot &&
        createPortal(
          <QueryTabStrip
            tabs={doc.tabs}
            activeTab={doc.activeTab}
            running={(id) => Boolean(running[id])}
            onSelect={(id) => {
              patch((d) => selectTab(d, id));
              setPicks((n) => n + 1);
            }}
            onAdd={() => {
              patch(addTab);
            }}
            onClose={close}
            onCloseOthers={closeOthers}
            onRename={(id, title) => {
              patch((d) => renameTab(d, id, title));
            }}
            onMove={(id, to) => {
              patch((d) => moveTab(d, id, to));
            }}
          />,
          tabSlot,
        )}
      {lost && (
        <div className="warn-banner" role="alert">
          {endText[lost]}{' '}
          <button
            type="button"
            onClick={() => {
              setLost(undefined);
            }}
          >
            Понятно
          </button>
        </div>
      )}
      {doc.tabs.map((t) => (
        <div key={t.id} className="query-tab-body" hidden={t.id !== doc.activeTab}>
          <QueryTabView
            connId={connId}
            profileId={profileId}
            connName={connName}
            prod={prod}
            editorId={doc.id}
            queries={doc.tabs.length}
            tab={t}
            active={t.id === doc.activeTab}
            visible={visible}
            focusSeq={focusSeq + picks}
            autorun={Boolean(doc.autorun) && t.id === doc.activeTab}
            tx={tx}
            locked={busyTab !== undefined && busyTab !== t.id}
            onText={onText}
            onTx={setTx}
            onRunning={onRunning}
            onAutorunDone={onAutorunDone}
            onOpenObject={onOpenObject}
            onDebugBlock={onDebugBlock}
          />
        </div>
      ))}
      {stoppingTab && (
        <StopScriptDialog
          title={stoppingTab.title}
          onStop={() => {
            setStopping(undefined);
            proceed(stoppingTab.id);
          }}
          onCancel={() => {
            setStopping(undefined);
          }}
        />
      )}
      {asking && askingTab && (
        <CloseTxDialog
          title={askingTab.title}
          message={
            tx.dirty
              ? 'Вкладка работала в открытой транзакции редактора, в ней есть незакоммиченные изменения. Commit и Rollback завершат транзакцию всех вкладок редактора.'
              : 'Вкладка работала в открытой транзакции редактора. Commit и Rollback завершат транзакцию всех вкладок редактора.'
          }
          error={closeError}
          onCommit={() => {
            endAndClose(askingTab.id, asking.also, true);
          }}
          onRollback={() => {
            endAndClose(askingTab.id, asking.also, false);
          }}
          onCancel={() => {
            setAsking(undefined);
            setCloseError('');
          }}
        />
      )}
    </div>
  );
}
