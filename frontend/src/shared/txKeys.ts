// TxKey is what a key press asks of the transaction of a tab.
export type TxKey = 'commit' | 'rollback';

interface Keys {
  ctrlKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
  metaKey: boolean;
  code: string;
}

// txKey reads Ctrl+Alt+C and Ctrl+Alt+R, as in IBExpert. e.code: the same
// key in any keyboard layout.
export function txKey(e: Keys): TxKey | undefined {
  if (!e.ctrlKey || !e.altKey || e.shiftKey || e.metaKey) return undefined;
  if (e.code === 'KeyC') return 'commit';
  if (e.code === 'KeyR') return 'rollback';
  return undefined;
}
