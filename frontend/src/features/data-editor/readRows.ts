import { Fetch } from '../../wailsjs/go/api/App';
import type { query } from '../../wailsjs/go/models';

const chunk = 10_000;

// readUpTo goes on reading a fresh result until it has as many rows as were
// on the screen before: the grid then stays where it was.
export async function readUpTo(
  connId: string,
  docId: string,
  first: Pick<query.Result, 'rows' | 'more'>,
  count: number,
): Promise<{ rows: unknown[][]; more: boolean }> {
  let { rows, more } = first;
  while (more && rows.length < count) {
    const p = await Fetch(connId, docId, Math.min(chunk, count - rows.length));
    rows = [...rows, ...p.rows];
    more = p.more;
  }
  return { rows, more };
}
