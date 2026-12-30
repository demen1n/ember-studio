import { useEffect, useState } from 'react';

import type { ConnectionCommands } from '../features/connections/connectionMenu';
import { ConnectionPicker } from '../features/connections/ConnectionPicker';
import { DropDialog } from '../features/connections/DropDialog';
import { PasswordDialog } from '../features/connections/PasswordDialog';
import { ProfileForm } from '../features/connections/ProfileForm';
import { useConnectionsPanel } from '../features/connections/useConnectionsPanel';
import { type OpenRequest, Workspace } from '../features/workspace/Workspace';
import { ExtractDialog } from '../features/extract/ExtractDialog';
import { OpenLogs, Version } from '../wailsjs/go/api/App';
import type { api } from '../wailsjs/go/models';
import { ErrorBanner } from '../shared/ErrorBanner';
import { ErrorBoundary } from '../shared/ErrorBoundary';
import { Modal } from '../shared/Modal';
import { report } from '../shared/report';
import { SettingsDialog } from '../features/settings/SettingsDialog';
import { SnippetsDialog } from '../features/snippets/SnippetsDialog';
import { AboutDialog } from '../features/about/AboutDialog';
import { CrashBanner } from '../features/about/CrashBanner';
import { BackupBanners } from '../features/backups/BackupBanners';
import { BackupsDialog } from '../features/backups/BackupsDialog';
import { QuitDialog } from './QuitDialog';
import { StatusBar } from './StatusBar';
import { UnsavedDialog } from './UnsavedDialog';
import { useQuit } from './useQuit';
import './App.css';

export function App() {
  const panel = useConnectionsPanel();
  const [version, setVersion] = useState('');
  const [openRequest, setOpenRequest] = useState<OpenRequest>();
  const [extracting, setExtracting] = useState<api.Connection>();
  const [settings, setSettings] = useState(false);
  const [snippets, setSnippets] = useState(false);
  const [about, setAbout] = useState(false);
  const [backups, setBackups] = useState(false);
  const quit = useQuit(panel.losses.length > 0);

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
  const openSettings = () => {
    setSettings(true);
  };
  const openSnippets = () => {
    setSettings(false);
    setSnippets(true);
  };
  const openBackups = () => {
    setSettings(false);
    setBackups(true);
  };
  const openAbout = () => {
    setAbout(true);
  };
  const openLogs = () => {
    OpenLogs().catch((e: unknown) => {
      report('open logs', e);
    });
  };
  const commands: ConnectionCommands = {
    select: panel.select,
    openTool: (connId, tool) => {
      openIn({ connId, type: 'tool', tool, seq: Date.now() });
    },
    extract: (connId) => {
      setExtracting(panel.connections.find((c) => c.id === connId));
    },
    reconnect: panel.reconnect,
    disconnect: panel.disconnect,
    connectNew: () => {
      panel.setPicking(true);
    },
  };
  const picker = (onClose?: () => void) => (
    <ConnectionPicker
      profiles={panel.profiles}
      openProfiles={panel.connections.map((c) => c.profileId)}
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
      onClose={onClose}
    />
  );

  return (
    <div className="app">
      {panel.error && <ErrorBanner text={panel.error} onHide={panel.clearError} />}
      <CrashBanner onLogs={openLogs} />
      <BackupBanners onBackups={openBackups} />
      <main className="app-main">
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
                busyId={panel.busy}
                hidden={c.id !== panel.active?.id}
                uncommitted={(id) => panel.uncommitted.some((t) => t.connId === id)}
                commands={commands}
                onSnippets={openSnippets}
                onSettings={openSettings}
                onLogs={openLogs}
                onAbout={openAbout}
                onBackups={openBackups}
                onTabState={panel.reportTabs}
              />
            )}
          </ErrorBoundary>
        ))}
        {!panel.active && panel.profilesLoaded && <div className="start">{picker()}</div>}
      </main>
      <StatusBar
        version={version}
        connections={panel.connections}
        active={panel.active}
        busyId={panel.busy}
        offline={!!panel.active && !!panel.offline[panel.active.id]}
        connecting={panel.connecting}
        reopening={panel.reopening}
        onCancelConnect={panel.cancelConnect}
        openTx={panel.uncommitted}
        commands={commands}
        onShowTx={(t) => {
          openIn({ connId: t.connId, type: 'tab', docId: t.docId, seq: Date.now() });
        }}
        onSettings={openSettings}
        onLogs={openLogs}
        onAbout={openAbout}
        onBackups={openBackups}
      />

      {panel.picking && panel.active && (
        <Modal
          label="Подключиться к базе"
          className="picker-modal"
          onClose={() => {
            panel.setPicking(false);
          }}
        >
          {picker(() => {
            panel.setPicking(false);
          })}
        </Modal>
      )}
      {panel.editing.mode !== 'closed' && (
        <ProfileForm
          initial={panel.editing.mode === 'edit' ? panel.editing.profile : undefined}
          onSave={panel.save}
          onCancel={() => {
            panel.setEditing({ mode: 'closed' });
          }}
        />
      )}
      {settings && (
        <SettingsDialog
          onSnippets={openSnippets}
          onBackups={openBackups}
          onClose={() => {
            setSettings(false);
          }}
        />
      )}
      {backups && (
        <BackupsDialog
          busy={panel.losses.length > 0}
          onQuit={quit.accept}
          onClose={() => {
            setBackups(false);
          }}
        />
      )}
      {about && (
        <AboutDialog
          onLogs={openLogs}
          onClose={() => {
            setAbout(false);
          }}
        />
      )}
      {snippets && (
        <SnippetsDialog
          onClose={() => {
            setSnippets(false);
          }}
        />
      )}
      {extracting && (
        <ExtractDialog
          connId={extracting.id}
          name={extracting.name}
          onScript={(text) => {
            openIn({
              connId: extracting.id,
              type: 'script',
              name: 'структура.sql',
              text,
              seq: Date.now(),
            });
          }}
          onClose={() => {
            setExtracting(undefined);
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
      {panel.removing && (
        <Modal
          title={<>Удалить подключение «{panel.removing.name}»?</>}
          alert
          onClose={panel.cancelRemove}
        >
          <div>Настройки и сохранённый пароль будут удалены. С самой базой ничего не случится.</div>
          <div className="actions">
            <span className="grow" />
            <button type="button" className="danger" onClick={panel.acceptRemove}>
              Удалить
            </button>
            <button type="button" onClick={panel.cancelRemove} autoFocus>
              Отмена
            </button>
          </div>
        </Modal>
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
      {quit.question?.about === 'losses' && (
        <QuitDialog
          losses={panel.losses}
          onShow={(connId, docId) => {
            quit.cancel();
            openIn({ connId, type: 'tab', docId, seq: Date.now() });
          }}
          onAccept={quit.accept}
          onCancel={quit.cancel}
        />
      )}
      {quit.question?.about === 'unsaved' && (
        <UnsavedDialog
          error={quit.question.error}
          saving={quit.saving}
          onRetry={quit.accept}
          onQuit={quit.force}
          onCancel={quit.cancel}
        />
      )}
    </div>
  );
}
