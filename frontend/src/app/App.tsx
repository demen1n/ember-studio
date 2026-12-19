import { useEffect, useState } from 'react';

import type { ConnectionCommands } from '../features/connections/connectionMenu';
import { ConnectionTabs } from '../features/connections/ConnectionTabs';
import { DropDialog } from '../features/connections/DropDialog';
import { PasswordDialog } from '../features/connections/PasswordDialog';
import { ProfileForm } from '../features/connections/ProfileForm';
import { ProfileList } from '../features/connections/ProfileList';
import { useConnectionsPanel } from '../features/connections/useConnectionsPanel';
import { type OpenRequest, Workspace } from '../features/workspace/Workspace';
import { OpenLogs, Version } from '../wailsjs/go/api/App';
import { ErrorBoundary } from '../shared/ErrorBoundary';
import { Mark } from '../shared/Icon';
import { report } from '../shared/report';
import { Splitter } from '../shared/Splitter';
import { useStoredFlag, useStoredSize } from '../shared/useStoredSize';
import { SettingsDialog } from '../features/settings/SettingsDialog';
import { StatusBar } from './StatusBar';
import './App.css';

export function App() {
  const panel = useConnectionsPanel();
  const [version, setVersion] = useState('');
  const [openRequest, setOpenRequest] = useState<OpenRequest>();
  const [settings, setSettings] = useState(false);
  const [listW, setListW] = useStoredSize('profiles', 260, 160, 600);
  const [listOpen, setListOpen] = useStoredFlag('profiles', true);

  useEffect(() => {
    Version()
      .then(setVersion)
      .catch(() => {
        setVersion('?');
      });
  }, []);

  const openIn = (r: OpenRequest) => {
    panel.select(r.connId);
    setOpenRequest(r);
  };
  const commands: ConnectionCommands = {
    select: panel.select,
    openTool: (connId, tool) => {
      openIn({ connId, type: 'tool', tool, seq: Date.now() });
    },
    reconnect: panel.reconnect,
    disconnect: panel.disconnect,
    connectNew: listOpen
      ? undefined
      : () => {
          setListOpen(true);
        },
  };

  return (
    <div className="app">
      {panel.error && (
        <div className="error-banner" onClick={panel.clearError} title="Скрыть">
          {panel.error}
        </div>
      )}
      <div className="app-body">
        {listOpen && (
          <div className="side-pane" style={{ width: listW }}>
            <ProfileList
              profiles={panel.profiles}
              onConnect={(p) => {
                panel.connect(p);
              }}
              onEdit={(profile) => {
                panel.setEditing({ mode: 'edit', profile });
              }}
              onDelete={panel.remove}
              onNew={() => {
                panel.setEditing({ mode: 'new' });
              }}
            />
          </div>
        )}
        <Splitter
          size={listW}
          onResize={setListW}
          collapsed={!listOpen}
          onToggle={() => {
            setListOpen(!listOpen);
          }}
        />
        <main className="app-main">
          <ConnectionTabs
            connections={panel.connections}
            activeId={panel.active?.id}
            onSelect={panel.select}
            onClose={panel.disconnect}
          />
          {panel.connections.map((c) => (
            <ErrorBoundary
              key={c.id}
              where="workspace"
              title={`Вкладка соединения «${c.name}» не может быть показана`}
              hint="Переподключение откатит открытые транзакции и откроет вкладку заново. Текст SQL-редакторов сохранён в черновиках."
              action="Переподключиться"
              hidden={c.id !== panel.active?.id}
              onRestart={() => {
                panel.reconnect(c.id);
              }}
              restartKey={panel.gens[c.id] ?? 0}
            >
              {() => (
                <Workspace
                  connection={c}
                  connections={panel.connections}
                  openRequest={openRequest}
                  onOpenIn={openIn}
                  gen={panel.gens[c.id] ?? 0}
                  hidden={c.id !== panel.active?.id}
                  onTabState={panel.reportTabs}
                />
              )}
            </ErrorBoundary>
          ))}
          {!panel.active && (
            <div className="empty welcome muted">
              <Mark size={56} />
              Выберите подключение слева или создайте новое
            </div>
          )}
        </main>
      </div>
      <StatusBar
        version={version}
        connections={panel.connections}
        active={panel.active}
        busyId={panel.busy}
        openTx={panel.uncommitted}
        commands={commands}
        onShowTx={(t) => {
          openIn({ connId: t.connId, type: 'tab', docId: t.docId, seq: Date.now() });
        }}
        onSettings={() => {
          setSettings(true);
        }}
        onLogs={() => {
          OpenLogs().catch((e: unknown) => {
            report('open logs', e);
          });
        }}
      />

      {panel.editing.mode !== 'closed' && (
        <div className="modal-backdrop">
          <div className="modal">
            <ProfileForm
              initial={panel.editing.mode === 'edit' ? panel.editing.profile : undefined}
              onSave={panel.save}
              onCancel={() => {
                panel.setEditing({ mode: 'closed' });
              }}
            />
          </div>
        </div>
      )}
      {settings && (
        <SettingsDialog
          onClose={() => {
            setSettings(false);
          }}
        />
      )}
      {panel.dropping && (
        <DropDialog
          name={panel.dropping.conn.name}
          reconnect={panel.dropping.reconnect}
          tabs={panel.dropping.tabs}
          onAccept={panel.acceptDrop}
          onCancel={panel.cancelDrop}
        />
      )}
      {panel.askPassword && (
        <PasswordDialog
          profileName={panel.askPassword.profile.name}
          onSubmit={panel.submitPassword}
          onCancel={() => {
            panel.setAskPassword(undefined);
          }}
        />
      )}
    </div>
  );
}
