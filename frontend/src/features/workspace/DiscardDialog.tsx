interface DiscardDialogProps {
  title: string;
  onDiscard: () => void;
  onCancel: () => void;
}

// DiscardDialog asks before closing an object editor with edits that were
// not compiled.
export function DiscardDialog({ title, onDiscard, onCancel }: DiscardDialogProps) {
  return (
    <div className="modal-backdrop">
      <div className="modal">
        <h2>Закрыть «{title}»?</h2>
        <div>Изменения не скомпилированы и пропадут.</div>
        <div className="actions">
          <span className="grow" />
          <button type="button" className="danger" onClick={onDiscard}>
            Закрыть без компиляции
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
