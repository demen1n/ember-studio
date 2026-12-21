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
    <div
      className="modal-backdrop"
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return;
        e.stopPropagation();
        onCancel();
      }}
    >
      <div className="modal">
        <h2>Сохранить изменения в PROD?</h2>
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
      </div>
    </div>
  );
}
