import { connectionItems, type ConnectionCommands } from '../connections/connectionMenu';
import type { Entry } from '../palette/rank';
import type { api } from '../../wailsjs/go/models';
import { type Doc, docTitle } from './useDocs';

export interface WorkspaceCommands {
  newSql: () => void;
  newScript: () => void;
  openScript: () => void;
  importData: () => void;
  go: (by: -1 | 1) => void; // over the tabs shown before
  reopen: () => void; // the tab closed last
  tabs: () => void; // the list of open tabs
  snippets: () => void;
  settings: () => void;
  logs: () => void;
  about: () => void;
  backups: () => void;
  statistics: () => void; // of all indices
  showTab: (id: string) => void;
}

// commandEntries are the commands of the palette: those of the window and of
// the connection, then the open tabs and the other connections.
export function commandEntries(
  conn: api.Connection,
  connections: api.Connection[],
  docs: Doc[],
  busy: boolean,
  cmd: WorkspaceCommands,
  conns: ConnectionCommands,
): Entry[] {
  const c = (label: string, run: () => void, detail = '', hint?: string): Entry => ({
    key: `${detail}:${label}`,
    label,
    detail,
    hint,
    run,
  });
  return [
    c('Новый SQL-редактор', cmd.newSql),
    c('Новый скрипт', cmd.newScript),
    c('Открыть скрипт из файла…', cmd.openScript),
    c('Импорт данных в таблицу…', cmd.importData),
    c('Открытые вкладки…', cmd.tabs, '', 'Ctrl+E'),
    c('Вернуть закрытую вкладку', cmd.reopen, '', 'Ctrl+Shift+T'),
    c(
      'Назад',
      () => {
        cmd.go(-1);
      },
      '',
      'Alt+←',
    ),
    c(
      'Вперёд',
      () => {
        cmd.go(1);
      },
      '',
      'Alt+→',
    ),
    ...connectionItems(conn, busy, conns)
      .filter((i) => !i.disabled)
      .map((i) => c(i.label, i.onClick, conn.name, i.hint)),
    c('Подключиться к базе…', conns.connectNew),
    c('Пересчитать статистику всех индексов…', cmd.statistics, conn.name),
    c('Сниппеты…', cmd.snippets),
    c('Настройки', cmd.settings),
    c('Резервные копии…', cmd.backups),
    c('Открыть папку с логами', cmd.logs),
    c('О программе, проверить новую версию…', cmd.about),
    ...docs.map((d) => ({
      ...c(
        docTitle(d),
        () => {
          cmd.showTab(d.id);
        },
        'вкладка',
      ),
      key: `tab:${d.id}`,
    })),
    ...connections
      .filter((o) => o.id !== conn.id)
      .map((o) => ({
        ...c(
          o.name,
          () => {
            conns.select(o.id);
          },
          'соединение',
        ),
        key: `conn:${o.id}`,
      })),
  ];
}
