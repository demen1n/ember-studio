import type { ColDef } from 'ag-grid-community';

import type { monitor } from '../../wailsjs/go/models';
import { ageText, numberText, stateText } from './format';

type WithStats = { stats: monitor.Stats };

const stat = <T extends WithStats>(
  key: keyof monitor.Stats,
  header: string,
  tip: string,
): ColDef<T> => ({
  colId: key,
  headerName: header,
  headerTooltip: tip,
  type: 'rightAligned',
  width: 110,
  valueFormatter: (p) => (typeof p.value === 'number' ? numberText(p.value) : ''),
  valueGetter: (p) => p.data?.stats[key],
});

const stats = <T extends WithStats>(): ColDef<T>[] => [
  stat('reads', 'Reads', 'Страниц прочитано с диска'),
  stat('writes', 'Writes', 'Страниц записано на диск'),
  stat('fetches', 'Fetches', 'Страниц взято из кэша'),
  stat('marks', 'Marks', 'Страниц изменено'),
  stat('seqReads', 'Без индекса', 'Записей прочитано без индекса (natural)'),
  stat('idxReads', 'По индексу', 'Записей прочитано по индексу'),
  stat('inserts', 'Insert', 'Вставлено записей'),
  stat('updates', 'Update', 'Изменено записей'),
  stat('deletes', 'Delete', 'Удалено записей'),
];

// The columns below are in every list.
const id = <F extends string>(field: F, header: string) => ({
  field,
  headerName: header,
  type: 'rightAligned',
  width: 110,
  valueFormatter: (p: { value: unknown }) =>
    typeof p.value === 'number' && p.value > 0 ? String(p.value) : '',
});

const common = {
  state: {
    field: 'state' as const,
    headerName: 'Состояние',
    width: 120,
    valueFormatter: (p: { value: unknown }) => stateText(Number(p.value)),
  },
  since: { field: 'since' as const, headerName: 'Начало', width: 155 },
  // An empty start means that nothing runs: there is no age to show.
  age: <T extends { since: string; age: number }>(): ColDef<T> => ({
    colId: 'age',
    headerName: 'Длится',
    type: 'rightAligned',
    width: 115,
    valueGetter: (p) => (p.data?.since ? p.data.age : undefined),
    valueFormatter: (p) => (typeof p.value === 'number' ? ageText(p.value) : ''),
  }),
};

const baseName = (path: string) => path.split(/[\\/]/).at(-1) ?? path;

export const attachmentColumns: ColDef<monitor.Attachment>[] = [
  { ...id('id', 'ID'), pinned: 'left', width: 90 },
  { field: 'user', headerName: 'Пользователь', width: 130 },
  { field: 'role', headerName: 'Роль', width: 110 },
  common.state,
  {
    field: 'process',
    headerName: 'Программа',
    width: 170,
    valueFormatter: (p) => baseName(String(p.value ?? '')),
    tooltip: (p) => p.data?.process,
  },
  { field: 'address', headerName: 'Адрес', width: 160 },
  { field: 'host', headerName: 'Компьютер', width: 130 },
  { field: 'osUser', headerName: 'Пользователь ОС', width: 130 },
  common.since,
  common.age(),
  { field: 'charset', headerName: 'Кодировка', width: 100 },
  { field: 'pid', headerName: 'PID', type: 'rightAligned', width: 80 },
  { field: 'serverPid', headerName: 'PID сервера', type: 'rightAligned', width: 110 },
  { field: 'protocol', headerName: 'Протокол', width: 100 },
  { field: 'client', headerName: 'Клиент', width: 160 },
  ...stats<monitor.Attachment>(),
];

const lockText = (timeout: number) =>
  timeout < 0 ? 'WAIT' : timeout === 0 ? 'NO WAIT' : `${String(timeout)} с`;

export const transactionColumns: ColDef<monitor.Transaction>[] = [
  { ...id('id', 'ID'), pinned: 'left' },
  id('attachmentId', 'Подключение'),
  common.state,
  common.since,
  common.age(),
  { field: 'isolation', headerName: 'Изоляция', width: 250 },
  {
    field: 'lockTimeout',
    headerName: 'Блокировка',
    width: 110,
    valueFormatter: (p) => lockText(Number(p.value)),
  },
  {
    field: 'readOnly',
    headerName: 'Только чтение',
    width: 120,
    cellDataType: false,
    valueFormatter: (p) => (p.value ? 'да' : ''),
  },
  {
    field: 'oldestActive',
    headerName: 'Старейшая активная',
    headerTooltip: 'Старейшая активная транзакция на момент начала этой',
    type: 'rightAligned',
    width: 150,
  },
  ...stats<monitor.Transaction>(),
];

const oneLine = (sql: string) => sql.replace(/\s+/g, ' ').trim();

export const statementColumns: ColDef<monitor.Statement>[] = [
  { ...id('id', 'ID'), pinned: 'left', width: 100 },
  {
    field: 'sql',
    headerName: 'Запрос',
    width: 420,
    valueFormatter: (p) => oneLine(String(p.value ?? '')),
  },
  common.state,
  common.since,
  common.age(),
  id('attachmentId', 'Подключение'),
  id('transactionId', 'Транзакция'),
  ...stats<monitor.Statement>(),
];
