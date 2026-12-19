import type { ColDef } from 'ag-grid-community';

import type { Row } from '../results/ResultGrid';

const yes = (v: unknown) => (v ? 'да' : '');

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
