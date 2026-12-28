import { Modal } from '../../shared/Modal';

interface EndTxDialogProps {
  commit: boolean;
  prod: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

// EndTxDialog asks before changes are committed or rolled back. The focus
// is on the action: Ctrl+Alt+R and Enter roll back without the mouse (#83);
// Escape cancels.
export function EndTxDialog({ commit, prod, onConfirm, onCancel }: EndTxDialogProps) {
  return (
    <Modal
      title={
        <>
          {commit ? 'Закоммитить изменения' : 'Откатить изменения'}
          {prod ? ' в PROD?' : '?'}
        </>
      }
      alert
      onClose={onCancel}
    >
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
          autoFocus
          onClick={onConfirm}
        >
          {commit ? 'Commit' : 'Rollback'}
        </button>
        <button type="button" onClick={onCancel}>
          Отмена
        </button>
      </div>
    </Modal>
  );
}
