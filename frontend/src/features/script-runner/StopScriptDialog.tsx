interface StopScriptDialogProps {
  title: string;
  onStop: () => void;
  onCancel: () => void;
}

// StopScriptDialog asks before closing a tab whose script is running.
export function StopScriptDialog({ title, onStop, onCancel }: StopScriptDialogProps) {
  return (
    <div className="modal-backdrop">
      <div className="modal">
        <h2>Закрыть «{title}»?</h2>
        <div>
          Во вкладке выполняется скрипт: он будет остановлен, открытая транзакция скрипта откачена.
          Что скрипт уже закоммитил, останется.
        </div>
        <div className="actions">
          <span className="grow" />
          <button type="button" className="danger" onClick={onStop}>
            Остановить и закрыть
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
