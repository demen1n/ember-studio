import { Icon } from '../../shared/Icon';
import type { TxView } from './useSqlRunner';

interface TxControlProps {
  tx: TxView;
  queries: number; // query tabs of the editor, all in this transaction
  disabled: boolean;
  onCommit: () => void;
  onRollback: () => void;
}

// TxControl is the transaction of an SQL editor: its state and the two ways
// to end it. The buttons keep their place; with uncommitted changes the whole
// control is filled.
export function TxControl({ tx, queries, disabled, onCommit, onRollback }: TxControlProps) {
  const state = tx.dirty ? 'dirty' : tx.active ? 'open' : 'none';
  const text = {
    none: 'Нет транзакции',
    open: 'Транзакция открыта',
    dirty: 'Есть незакоммиченные изменения',
  }[state];
  return (
    <div className={`tx-control ${state}`} role="group" aria-label="Транзакция">
      <span className="tx-text" role="status" title={text}>
        <span className="tx-dot" aria-hidden="true" />
        <span>{text}</span>
      </span>
      {tx.active && queries > 1 && (
        <span
          className="tx-shared"
          title="Commit и Rollback действуют на все запросы этого редактора"
        >
          общая, запросов: {queries}
        </span>
      )}
      <button
        type="button"
        disabled={!tx.active || disabled}
        onClick={onCommit}
        title="Ctrl+Alt+C: зафиксировать изменения всех запросов этого редактора"
      >
        <Icon name="commit" />
        Commit
      </button>
      <button
        type="button"
        disabled={!tx.active || disabled}
        onClick={onRollback}
        title="Ctrl+Alt+R: отменить изменения всех запросов этого редактора"
      >
        <Icon name="rollback" />
        Rollback
      </button>
    </div>
  );
}
