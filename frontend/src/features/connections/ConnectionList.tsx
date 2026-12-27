import { useState } from 'react';

import { ContextMenu } from '../../shared/ContextMenu';
import { Icon } from '../../shared/Icon';
import { menuAt, type MenuPlace } from '../../shared/menuAt';
import type { api } from '../../wailsjs/go/models';
import { type ConnectionCommands, connectionItems } from './connectionMenu';
import { asEnv, envLabel } from './env';

interface ConnectionListProps {
  connections: api.Connection[];
  activeId: string;
  busyId?: string; // being closed or reopened
  uncommitted: (connId: string) => boolean;
  commands: ConnectionCommands;
}

// ConnectionList is the top of the side column: the open connections, the
// objects of the active one are below.
export function ConnectionList(p: ConnectionListProps) {
  const { commands } = p;
  const [menu, setMenu] = useState<MenuPlace & { conn: api.Connection }>();
  return (
    <div className="conn-list">
      <div role="tablist" aria-orientation="vertical" className="conn-rows">
        {p.connections.map((c) => {
          const env = asEnv(c.env);
          const active = c.id === p.activeId;
          return (
            <div
              key={c.id}
              role="tab"
              aria-selected={active}
              className={`conn-row env-${env}${active ? ' active' : ''}`}
              title={c.name}
              onClick={() => {
                commands.select(c.id);
              }}
              onContextMenu={(e) => {
                e.preventDefault();
                setMenu({ x: e.clientX, y: e.clientY, conn: c });
              }}
            >
              <span className={`env-badge env-${env}`}>{envLabel[env]}</span>
              <span className="conn-name">{c.name}</span>
              {p.uncommitted(c.id) && (
                <span className="conn-dirty" title="Есть незакоммиченные изменения" />
              )}
              {c.readOnly && (
                <span className="conn-ro" title="Только чтение">
                  <Icon name="lock" />
                </span>
              )}
              {p.busyId === c.id && (
                <span
                  className="tab-running"
                  title="Соединение закрывается или открывается заново…"
                />
              )}
              <button
                type="button"
                title="Действия с соединением"
                onClick={(e) => {
                  e.stopPropagation();
                  setMenu({ ...menuAt(e.currentTarget), conn: c });
                }}
              >
                <Icon name="more" />
              </button>
              <button
                type="button"
                title="Отключиться"
                disabled={p.busyId === c.id}
                onClick={(e) => {
                  e.stopPropagation();
                  commands.disconnect(c.id);
                }}
              >
                <Icon name="close" size={14} />
              </button>
            </div>
          );
        })}
      </div>
      <button type="button" className="conn-add" onClick={commands.connectNew}>
        <Icon name="plus" />
        Подключиться к базе…
      </button>
      <div className="conn-tools">
        <button
          type="button"
          title="Поиск в метаданных (Ctrl+Shift+F)"
          onClick={() => {
            commands.openTool(p.activeId, 'search');
          }}
        >
          <Icon name="search" />
          <span>Поиск</span>
        </button>
        <button
          type="button"
          title="Подключения, транзакции и запросы на сервере"
          onClick={() => {
            commands.openTool(p.activeId, 'monitor');
          }}
        >
          <Icon name="activity" />
          <span>Мониторинг</span>
        </button>
        <button
          type="button"
          title="Сравнить структуру этой базы с другой открытой"
          onClick={() => {
            commands.openTool(p.activeId, 'compare');
          }}
        >
          <Icon name="compare" />
          <span>Сравнить</span>
        </button>
      </div>
      {menu && (
        <ContextMenu
          x={menu.x}
          y={menu.y}
          above={menu.above}
          items={connectionItems(menu.conn, p.busyId === menu.conn.id, commands)}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
    </div>
  );
}
