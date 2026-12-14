interface CloseTxDialogProps {
  title: string;
  message?: string;
  error: string;
  onCommit: () => void;
  onRollback: () => void;
  onCancel: () => void;
}

export function CloseTxDialog({
  title,
  message = 'В транзакции вкладки есть незакоммиченные изменения.',
  error,
  onCommit,
  onRollback,
  onCancel,
}: CloseTxDialogProps) {
  return (
    <div className="modal-backdrop">
      <div className="modal">
        <h2>Закрыть «{title}»?</h2>
        <div>{message}</div>
        {error && <div className="tree-error">{error}</div>}
        <div className="actions">
          <span className="grow" />
          <button type="button" className="primary" onClick={onCommit}>
            Commit
          </button>
          <button type="button" onClick={onRollback}>
            Rollback
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
