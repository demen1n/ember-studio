import { Modal } from '../shared/Modal';

interface UnsavedDialogProps {
  error: string;
  saving: boolean;
  onRetry: () => void;
  onQuit: () => void;
  onCancel: () => void;
}

// UnsavedDialog asks what to do when the tabs could not be saved before the
// program closes.
export function UnsavedDialog({ error, saving, onRetry, onQuit, onCancel }: UnsavedDialogProps) {
  return (
    <Modal title="Вкладки не сохранены" alert onClose={onCancel}>
      <div>
        Если выйти сейчас, последние изменения текста во вкладках пропадут. Освободите место на
        диске и повторите или вернитесь в редактор и скопируйте текст.
      </div>
      <div className="status-error">{error}</div>
      <div className="actions">
        <button type="button" className="danger" onClick={onQuit}>
          Выйти без сохранения
        </button>
        <span className="grow" />
        <button type="button" className="primary" disabled={saving} onClick={onRetry}>
          Повторить
        </button>
        <button type="button" onClick={onCancel} autoFocus>
          Вернуться в редактор
        </button>
      </div>
    </Modal>
  );
}
