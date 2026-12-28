interface CommitDialogProps {
  prod: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

// CommitDialog asks before the work of a debugged program is kept.
export function CommitDialog({ prod, onConfirm, onCancel }: CommitDialogProps) {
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
        <h2>Сохранить изменения отладки{prod ? ' в PROD' : ''}?</h2>
        <div>Всё, что изменено под отладчиком, останется в базе. Отменить это будет нельзя.</div>
        <div className="actions">
          <span className="grow" />
          <button type="button" className={prod ? 'danger' : 'primary'} onClick={onConfirm}>
            Commit
          </button>
          <button type="button" autoFocus onClick={onCancel}>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
