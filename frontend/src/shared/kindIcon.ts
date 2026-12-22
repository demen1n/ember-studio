import type { IconName } from './Icon';

// The kinds of database objects that have an icon of the same name.
const kinds = [
  'domain',
  'table',
  'view',
  'procedure',
  'function',
  'package',
  'trigger',
  'sequence',
  'exception',
  'index',
  'role',
] as const satisfies readonly IconName[];

export const kindIcon = (kind: string): IconName | undefined =>
  kind === 'generator' ? 'sequence' : kinds.find((k) => k === kind);
