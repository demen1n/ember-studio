import { api, type query } from '../../wailsjs/go/models';
import type { Ready } from './filter';

// filterConds are the conditions as Go takes them.
export const filterConds = (columns: query.Column[], used: Ready[]): api.FilterCond[] =>
  used.map((c) =>
    api.FilterCond.createFrom({
      or: c.or,
      column: columns[c.col]?.name ?? '',
      kind: c.kind,
      op: c.op,
      value: c.value,
    }),
  );
