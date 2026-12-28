import { Modal } from '../../shared/Modal';

interface SaveProdDialogProps {
  rows: number;
  onSave: () => void;
  onCancel: () => void;
}

// SaveProdDialog asks before edits are committed on PROD. The focus is on
// the action, as in EndTxDialog: Ctrl+Alt+C and Enter save without the
// mouse; Escape cancels.
export function SaveProdDialog({ rows, onSave, onCancel }: SaveProdDialogProps) {
  return (
    <Modal title="Сохранить изменения в PROD?" alert onClose={onCancel}>
      <div>Изменённых строк: {rows}. Изменения будут закоммичены сразу.</div>
      <div className="actions">
        <span className="grow" />
        <button type="button" className="danger" autoFocus onClick={onSave}>
          Сохранить
        </button>
        <button type="button" onClick={onCancel}>
          Отмена
        </button>
      </div>
    </Modal>
  );
}
