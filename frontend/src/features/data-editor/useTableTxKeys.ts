import type { RefObject } from 'react';

import { useTxKeys } from '../../shared/useTxKeys';
import type { useDataEditor } from './useDataEditor';

// useTableTxKeys gives the data tab of a table the keys of the SQL editor
// (#84): Ctrl+Alt+C saves the edits, Ctrl+Alt+R drops them and ends the
// transaction. txOpen is undefined outside the data tab: no keys there.
export function useTableTxKeys(
  root: RefObject<HTMLElement | null>,
  ed: ReturnType<typeof useDataEditor>,
  txOpen: boolean | undefined,
  save: () => void,
) {
  useTxKeys(root, txOpen !== undefined, (k) => {
    if (ed.busy) return;
    if (k === 'commit') {
      if (ed.pending > 0) save();
      return;
    }
    if (ed.pending > 0) ed.revert();
    if (txOpen) ed.endTx();
  });
}
