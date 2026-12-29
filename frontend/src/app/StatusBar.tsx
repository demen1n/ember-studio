import { useState } from 'react';

import { type ConnectionCommands, connectionItems } from '../features/connections/connectionMenu';
import { asEnv, envLabel } from '../features/connections/env';
import { ContextMenu, type MenuItem } from '../shared/ContextMenu';
import { Icon, Mark } from '../shared/Icon';
import { menuAt, type MenuPlace } from '../shared/menuAt';
import { useStoredFlag } from '../shared/useStoredSize';
import type { api } from '../wailsjs/go/models';

// OpenTx is a tab with uncommitted changes.
export interface OpenTx {
  connId: string;
  docId: string;
  title: string;
}

interface StatusBarProps {
  version: string;
  connections: api.Connection[];
  active?: api.Connection;
  busyId?: string;
  offline: boolean; // the server of the active connection does not answer
  connecting: api.Profile[]; // being opened
  reopening?: api.Profile;
  onCancelConnect: (profileId: string) => void;
  openTx: OpenTx[]; // of all connections
  commands: ConnectionCommands;
  onShowTx: (tx: OpenTx) => void;
  onSettings: () => void;
  onLogs: () => void;
  onBackups: () => void;
  onAbout: () => void;
}

interface Menu extends MenuPlace {
  items: MenuItem[];
}

function Connecting(p: { text: string; profile: api.Profile; bar: StatusBarProps }) {
  return (
    <span className="app-status-busy">
      {p.text} {p.profile.name}…{' '}
      <button
        type="button"
        onClick={() => {
          p.bar.onCancelConnect(p.profile.id);
        }}
      >
        Отменить
      </button>
    </span>
  );
}

// StatusBar says where the user works and what is not committed, whatever
// tab is open and even with the side column hidden.
export function StatusBar(p: StatusBarProps) {
  const { active, openTx, commands } = p;
  const [menu, setMenu] = useState<Menu>();
  const [sideOpen, setSideOpen] = useStoredFlag('explorer', true);
  const env = active && asEnv(active.env);
  const info = active
    ? `Firebird ${active.server.version} · ODS ${active.server.ods} · ${active.server.charset} · ${active.txMode}${active.server.cipher && ` · шифрование ${active.server.cipher}`}`
    : '';
  const open = (el: Element, items: MenuItem[]) => {
    setMenu({ ...menuAt(el), items });
  };

  const switchItems = (): MenuItem[] => [
    ...p.connections
      .filter((c) => c.id !== active?.id)
      .map((c) => ({
        label: `${envLabel[asEnv(c.env)]} · ${c.name}`,
        onClick: () => {
          commands.select(c.id);
        },
      })),
    { label: 'Подключиться к базе…', onClick: commands.connectNew },
    ...(active
      ? connectionItems(active, p.busyId === active.id, commands).map((it, i) =>
          i === 0 ? { ...it, divider: true } : it,
        )
      : []),
  ];

  const name = (t: OpenTx) => {
    const conn = p.connections.find((c) => c.id === t.connId)?.name ?? '';
    return t.connId === active?.id ? t.title : `${conn} / ${t.title}`;
  };

  return (
    <footer className={`app-status env-${env ?? 'none'}`}>
      {active && (
        <button
          type="button"
          title={sideOpen ? 'Скрыть левую колонку' : 'Показать левую колонку'}
          aria-pressed={sideOpen}
          onClick={() => {
            setSideOpen(!sideOpen);
          }}
        >
          <Icon name="sidebar" />
        </button>
      )}
      {active && env && (
        <button
          type="button"
          className="app-status-conn"
          title={`Сменить соединение, действия с ним\n${info}`}
          onClick={(e) => {
            open(e.currentTarget, switchItems());
          }}
        >
          {envLabel[env]} · {active.name}
          <Icon name="up" size={14} />
        </button>
      )}
      {p.reopening && <Connecting text="переподключение к" profile={p.reopening} bar={p} />}
      {p.busyId && !p.reopening && <span>отключение…</span>}
      {p.offline && !p.busyId && (
        <span
          className="app-status-offline"
          role="status"
          title="Сервер не отвечает. Подключение восстановится само, как только появится связь"
        >
          Нет связи, подключаюсь снова…
        </span>
      )}
      {p.connecting.map((c) => (
        <Connecting key={c.id} text="подключение к" profile={c} bar={p} />
      ))}
      {env === 'prod' && (
        <span className="app-status-prod">каждое изменение требует подтверждения</span>
      )}
      {active?.readOnly && <span>только чтение</span>}
      {active && !active.server.cipher && (
        <span
          className="app-status-plain"
          title="Запросы и данные идут по сети открытым текстом: сервер не предложил шифрование. Запретить такое можно в настройках подключения"
        >
          без шифрования
        </span>
      )}
      {active && (
        <span className="app-status-info" title="Сервер, кодировка базы и транзакции SQL-вкладок">
          {info}
        </span>
      )}
      <span className="grow" />
      {openTx.length > 0 && (
        <button
          type="button"
          className="app-status-tx"
          title="Перейти к вкладке с незакоммиченными изменениями"
          onClick={(e) => {
            const [first] = openTx;
            if (openTx.length === 1 && first) {
              p.onShowTx(first);
              return;
            }
            open(
              e.currentTarget,
              openTx.map((t, i) => ({
                label: `${String(i + 1)}. ${name(t)}`,
                onClick: () => {
                  p.onShowTx(t);
                },
              })),
            );
          }}
        >
          <span className="tx-dot" />
          Не закоммичено:{' '}
          {openTx.length === 1 && openTx[0] ? name(openTx[0]) : `${String(openTx.length)} вкл.`}
        </button>
      )}
      <button
        type="button"
        title="Настройки, логи, версия"
        onClick={(e) => {
          open(e.currentTarget, [
            { label: 'Настройки…', onClick: p.onSettings },
            { label: 'Резервные копии…', onClick: p.onBackups },
            { label: 'Открыть папку с логами', onClick: p.onLogs },
            {
              label: `О программе, версия ${p.version}…`,
              divider: true,
              onClick: p.onAbout,
            },
          ]);
        }}
      >
        <Mark size={16} />
        Ember
        <Icon name="up" size={14} />
      </button>
      {menu && (
        <ContextMenu
          {...menu}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
    </footer>
  );
}
