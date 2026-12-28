import { Modal } from '../../shared/Modal';

interface DropDialogProps {
  name: string;
  reconnect: boolean;
  tabs: string[];
  onAccept: () => void;
  onCancel: () => void;
}

// DropDialog asks before a disconnect or reconnect loses changes in tabs.
export function DropDialog({ name, reconnect, tabs, onAccept, onCancel }: DropDialogProps) {
  return (
    <Modal
      title={
        <>
          {reconnect ? 'Переподключиться к' : 'Отключиться от'} «{name}»?
        </>
      }
      alert
      onClose={onCancel}
    >
      <div>
        Незакоммиченные транзакции будут откачены, неприменённые изменения пропадут, выполняющиеся
        запросы, скрипты и загрузки остановятся. Это затронет вкладки:
      </div>
      <ul className="drop-tabs">
        {tabs.map((t, i) => (
          <li key={`${String(i)}-${t}`}>{t}</li>
        ))}
      </ul>
      <div className="actions">
        <span className="grow" />
        <button type="button" className="danger" onClick={onAccept}>
          {reconnect ? 'Переподключиться' : 'Отключиться'}
        </button>
        <button type="button" onClick={onCancel} autoFocus>
          Отмена
        </button>
      </div>
    </Modal>
  );
}
