import type { IconName } from '../../shared/Icon';
import { kindIcon } from '../../shared/kindIcon';
import type { Doc } from './useDocs';

const icons = {
  sql: 'sql',
  script: 'file',
  import: 'download',
  search: 'search',
  compare: 'compare',
  monitor: 'activity',
  validity: 'exception',
  debug: 'procedure',
} as const;

export function docIcon(d: Doc): IconName {
  if (d.type !== 'object') return icons[d.type];
  return kindIcon(d.kind) ?? 'table';
}
