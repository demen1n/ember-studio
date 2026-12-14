import { type KeyboardEvent, useCallback, useState } from 'react';

import { CloseDoc } from '../../wailsjs/go/api/App';
import type { SqlDoc } from '../workspace/useDocs';
import { QueryTabStrip } from './QueryTabStrip';
import { QueryTabView } from './QueryTabView';
import { addTab, closeTab, moveTab, renameTab, selectTab, setTabText, stepTab } from './queryTabs';
import { noTx, type TxView } from './useSqlRunner';

interface SqlDocViewProps {
  connId: string;
  profileId: string;
  prod: boolean;
  doc: SqlDoc;
  onPatch: (id: string, patch: (d: SqlDoc) => SqlDoc) => void;
  onTx: (id: string, tx: TxView) => void;
  onOpenObject: (kind: string, name: string) => void;
}

// SqlDocView is an SQL editor: query tabs that share one transaction. One
// statement runs at a time; the other tabs wait.
export function SqlDocView({
  connId,
  profileId,
  prod,
  doc,
  onPatch,
  onTx,
  onOpenObject,
}: SqlDocViewProps) {
  const [tx, setTxState] = useState<TxView>(noTx);
  const [running, setRunning] = useState<Record<string, boolean>>({});
  const busyTab = Object.keys(running).find((k) => running[k]);

  const setTx = useCallback(
    (t: TxView) => {
      setTxState(t);
      onTx(doc.id, t);
    },
    [doc.id, onTx],
  );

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

  // Closing a tab drops its result; the transaction stays with the editor.
  const close = (tabId: string) => {
    if (doc.tabs.length === 1 || running[tabId]) return;
    CloseDoc(connId, `${doc.id}/${tabId}`, false).catch(() => undefined);
    setRunning((m) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== tabId)));
    patch((d) => closeTab(d, tabId));
  };

  // Ctrl+T, Ctrl+W, Ctrl+Tab and Ctrl+PgDn/PgUp work on the query tabs.
  // e.code: the same key in any keyboard layout.
  const tabKeys = (e: KeyboardEvent<HTMLDivElement>) => {
    if (!e.ctrlKey || e.altKey || e.metaKey) return;
    const back = e.shiftKey;
    if (back && e.code !== 'Tab') return;
    switch (e.code) {
      case 'Tab':
        patch((d) => stepTab(d, back ? -1 : 1));
        break;
      case 'PageDown':
        patch((d) => stepTab(d, 1));
        break;
      case 'PageUp':
        patch((d) => stepTab(d, -1));
        break;
      case 'KeyT':
        patch(addTab);
        break;
      case 'KeyW':
        close(doc.activeTab);
        break;
      default:
        return;
    }
    e.preventDefault();
    e.stopPropagation();
  };

  return (
    <div className="sql-editor-doc" onKeyDownCapture={tabKeys}>
      <QueryTabStrip
        tabs={doc.tabs}
        activeTab={doc.activeTab}
        running={(id) => Boolean(running[id])}
        onSelect={(id) => {
          patch((d) => selectTab(d, id));
        }}
        onAdd={() => {
          patch(addTab);
        }}
        onClose={close}
        onRename={(id, title) => {
          patch((d) => renameTab(d, id, title));
        }}
        onMove={(id, to) => {
          patch((d) => moveTab(d, id, to));
        }}
      />
      {doc.tabs.map((t) => (
        <div key={t.id} className="query-tab-body" hidden={t.id !== doc.activeTab}>
          <QueryTabView
            connId={connId}
            profileId={profileId}
            prod={prod}
            editorId={doc.id}
            tab={t}
            active={t.id === doc.activeTab}
            autorun={Boolean(doc.autorun) && t.id === doc.activeTab}
            tx={tx}
            locked={busyTab !== undefined && busyTab !== t.id}
            onText={onText}
            onTx={setTx}
            onRunning={onRunning}
            onAutorunDone={onAutorunDone}
            onOpenObject={onOpenObject}
          />
        </div>
      ))}
    </div>
  );
}
