export type TxStateName = 'none' | 'open' | 'dirty';

const texts: Record<TxStateName, string> = {
  none: 'Нет транзакции',
  open: 'Транзакция открыта',
  dirty: 'Есть незакоммиченные изменения',
};

// TxState tells the state of a transaction, the same in an SQL editor and
// in the data of a table. The colour comes from the .tx-control around it.
export function TxState({ state }: { state: TxStateName }) {
  return (
    <span className="tx-text" role="status" title={texts[state]}>
      <span className="tx-dot" aria-hidden="true" />
      <span>{texts[state]}</span>
    </span>
  );
}
