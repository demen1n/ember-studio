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
    <div className="modal-backdrop">
      <div className="modal">
        <h2>
          {reconnect ? 'Переподключиться к' : 'Отключиться от'} «{name}»?
        </h2>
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
      </div>
    </div>
  );
}
