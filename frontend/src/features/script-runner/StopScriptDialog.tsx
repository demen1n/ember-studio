interface StopScriptDialogProps {
  title: string;
  query?: boolean; // a statement of the editor runs, not only a script
  debugging?: boolean; // the statement is one of a debugged procedure
  onStop: () => void;
  onCancel: () => void;
}

// StopScriptDialog asks before closing a tab whose script or query is running.
export function StopScriptDialog({
  title,
  query,
  debugging,
  onStop,
  onCancel,
}: StopScriptDialogProps) {
  return (
    <div className="modal-backdrop">
      <div className="modal">
        <h2>Закрыть «{title}»?</h2>
        <div>
          {debugging
            ? 'Отладчик выполняет оператор: он будет прерван, транзакция отладчика откачена.'
            : query
              ? 'Во вкладке выполняется запрос: он будет прерван, транзакция редактора откачена вместе с незакоммиченными изменениями.'
              : 'Во вкладке выполняется скрипт: он будет остановлен, открытая транзакция скрипта откачена. Что скрипт уже закоммитил, останется.'}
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
