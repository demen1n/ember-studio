import type { MenuItem } from '../../shared/ContextMenu';
import type { api } from '../../wailsjs/go/models';

// Tool is a tab that works with the whole connection.
export type Tool = 'search' | 'monitor' | 'compare' | 'validity';

// ConnectionCommands act on an open connection.
export interface ConnectionCommands {
  select: (connId: string) => void;
  openTool: (connId: string, tool: Tool) => void;
  extract: (connId: string) => void; // the structure as a script
  reconnect: (connId: string) => void;
  disconnect: (connId: string) => void;
  connectNew: () => void;
}

// connectionItems are the menu of a connection, the same in the list and in
// the status bar.
export function connectionItems(c: api.Connection, busy: boolean, cmd: ConnectionCommands) {
  const items: MenuItem[] = [
    {
      label: 'Поиск в метаданных',
      hint: 'Ctrl+Shift+F',
      onClick: () => {
        cmd.openTool(c.id, 'search');
      },
    },
    {
      label: 'Мониторинг сервера',
      onClick: () => {
        cmd.openTool(c.id, 'monitor');
      },
    },
    {
      label: 'Сравнить структуру с другой базой…',
      onClick: () => {
        cmd.openTool(c.id, 'compare');
      },
    },
    {
      label: 'Недействительные объекты',
      onClick: () => {
        cmd.openTool(c.id, 'validity');
      },
    },
    {
      label: 'Извлечь структуру…',
      onClick: () => {
        cmd.extract(c.id);
      },
    },
    {
      label: 'Переподключиться',
      disabled: busy,
      divider: true,
      onClick: () => {
        cmd.reconnect(c.id);
      },
    },
    {
      label: 'Отключиться',
      disabled: busy,
      onClick: () => {
        cmd.disconnect(c.id);
      },
    },
  ];
  return items;
}
