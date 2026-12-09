import type { ColDef } from 'ag-grid-community';

import type { Row } from '../results/ResultGrid';

const yes = (v: unknown) => (v ? '✓' : '');

export const fieldColumns: ColDef<Row>[] = [
  { field: 'position', headerName: '#', width: 60 },
  { field: 'name', headerName: 'Имя' },
  { field: 'type', headerName: 'Тип' },
  { field: 'domain', headerName: 'Домен' },
  { field: 'notNull', headerName: 'NOT NULL', width: 100, valueFormatter: (p) => yes(p.value) },
  { field: 'default', headerName: 'DEFAULT' },
  { field: 'computed', headerName: 'COMPUTED BY' },
  { field: 'identity', headerName: 'IDENTITY' },
  { field: 'collation', headerName: 'COLLATE' },
  { field: 'description', headerName: 'Описание', flex: 1 },
];

export const keyColumns: ColDef<Row>[] = [
  { field: 'name', headerName: 'Имя' },
  { field: 'kind', headerName: 'Тип' },
  { field: 'fields', headerName: 'Поля' },
  { field: 'ref', headerName: 'Ссылается на' },
  { field: 'onUpdate', headerName: 'ON UPDATE' },
  { field: 'onDelete', headerName: 'ON DELETE' },
  { field: 'check', headerName: 'CHECK', flex: 1 },
  { field: 'index', headerName: 'Индекс' },
];

export const indexColumns: ColDef<Row>[] = [
  { field: 'name', headerName: 'Имя' },
  { field: 'fields', headerName: 'Поля', flex: 1 },
  { field: 'unique', headerName: 'UNIQUE', width: 90, valueFormatter: (p) => yes(p.value) },
  { field: 'descending', headerName: 'DESC', width: 80, valueFormatter: (p) => yes(p.value) },
  { field: 'active', headerName: 'Активен', width: 90, valueFormatter: (p) => yes(p.value) },
  { field: 'condition', headerName: 'WHERE' },
  { field: 'constraint', headerName: 'Ограничение' },
  { field: 'description', headerName: 'Описание' },
];

export const triggerColumns: ColDef<Row>[] = [
  { field: 'name', headerName: 'Имя' },
  { field: 'type', headerName: 'Тип', flex: 1 },
  { field: 'position', headerName: 'Позиция', width: 100 },
  { field: 'active', headerName: 'Активен', width: 90, valueFormatter: (p) => yes(p.value) },
];
