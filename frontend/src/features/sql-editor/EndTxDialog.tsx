interface EndTxDialogProps {
  commit: boolean;
  prod: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

// EndTxDialog asks before changes are committed or rolled back. The focus
// is on «Отмена»: a stray Enter or Space must not end the transaction.
export function EndTxDialog({ commit, prod, onConfirm, onCancel }: EndTxDialogProps) {
  return (
    <div
      className="modal-backdrop"
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return;
        e.stopPropagation();
        onCancel();
      }}
    >
      <div className="modal">
        <h2>
          {commit ? 'Закоммитить изменения' : 'Откатить изменения'}
          {prod ? ' в PROD?' : '?'}
        </h2>
        <div>
          {commit
            ? 'Изменения всех вкладок этого редактора будут сохранены в базе, отменить это будет нельзя.'
            : 'Незакоммиченные изменения всех вкладок этого редактора будут потеряны.'}
        </div>
        <div className="actions">
          <span className="grow" />
          <button
            type="button"
            className={prod || !commit ? 'danger' : 'primary'}
            onClick={onConfirm}
          >
            {commit ? 'Commit' : 'Rollback'}
          </button>
          <button type="button" autoFocus onClick={onCancel}>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
