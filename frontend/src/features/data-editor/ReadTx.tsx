import { TxState } from '../../shared/TxState';

interface ReadTxProps {
  open: boolean;
  busy: boolean;
  onEnd: () => void;
}

// ReadTx is the transaction that the data of a table are read in.
export function ReadTx({ open, busy, onEnd }: ReadTxProps) {
  const state = open ? 'open' : 'none';
  return (
    <div className={`tx-control ${state}`} role="group" aria-label="Транзакция">
      <TxState state={state} />
      <button
        type="button"
        disabled={!open || busy}
        onClick={onEnd}
        title="Завершить транзакцию чтения. Несохранённые правки останутся"
      >
        Завершить
      </button>
    </div>
  );
}
