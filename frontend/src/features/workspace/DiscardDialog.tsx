import { Modal } from '../../shared/Modal';

interface DiscardDialogProps {
  title: string;
  message: string;
  onDiscard: () => void;
  onCancel: () => void;
}

// DiscardDialog asks before closing a tab whose edits would be lost.
export function DiscardDialog({ title, message, onDiscard, onCancel }: DiscardDialogProps) {
  return (
    <Modal title={<>Закрыть «{title}»?</>} alert onClose={onCancel}>
      <div>{message}</div>
      <div className="actions">
        <span className="grow" />
        <button type="button" className="danger" onClick={onDiscard}>
          Закрыть без сохранения
        </button>
        <button type="button" onClick={onCancel} autoFocus>
          Отмена
        </button>
      </div>
    </Modal>
  );
}
