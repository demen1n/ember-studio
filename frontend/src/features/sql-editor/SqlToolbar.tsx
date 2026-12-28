import { TxControl } from './TxControl';
import type { TxView } from './useSqlRunner';
import { Icon } from '../../shared/Icon';

interface SqlToolbarProps {
  running: boolean;
  cancelling: boolean; // asked to stop, still running
  locked: boolean; // another query tab of the editor is running
  tx: TxView;
  queries: number; // query tabs of the editor
  onRun: () => void;
  onRunScript: () => void;
  scriptRunning: boolean;
  onCancel: () => void;
  onCommit: () => void;
  onRollback: () => void;
  onPrepare: () => void;
  onDebug: () => void;
}

// SqlToolbar has what acts on the text, at the left, and the transaction, at
// the right. What acts on the result is in the header of the result.
export function SqlToolbar(p: SqlToolbarProps) {
  return (
    <div className={`toolbar sql-toolbar sql-run${p.tx.dirty ? ' uncommitted' : ''}`}>
      <button
        type="button"
        className="primary"
        disabled={p.running || p.locked}
        onClick={p.onRun}
        title="F9 или Ctrl+Enter: оператор под курсором или выделение"
      >
        <Icon name="play" />
        Выполнить
      </button>
      <button
        type="button"
        className={`stop${p.running ? ' running' : ''}`}
        disabled={!p.running || p.cancelling}
        onClick={p.onCancel}
        title="Прервать запрос. Транзакция и её изменения остаются"
        aria-label="Прервать"
      >
        <Icon name="stop" />
      </button>
      <button
        type="button"
        className="quiet"
        disabled={p.running || p.locked}
        onClick={p.onPrepare}
        title="Ctrl+F9: проверить оператор на сервере и показать план, не выполняя"
      >
        <Icon name="prepare" />
        Подготовить
      </button>
      <button
        type="button"
        className="quiet"
        disabled={p.scriptRunning}
        onClick={p.onRunScript}
        title="Ctrl+Shift+Enter: весь текст как скрипт, в отдельной транзакции"
      >
        <Icon name="script" />
        Скрипт
      </button>
      <button
        type="button"
        className="quiet"
        onClick={p.onDebug}
        title="Пройти EXECUTE BLOCK под курсором или выделенный по шагам, в отдельной транзакции"
      >
        <Icon name="debug" />
        Отладить
      </button>
      <span className="grow" />
      <TxControl
        tx={p.tx}
        queries={p.queries}
        disabled={p.running || p.locked}
        onCommit={p.onCommit}
        onRollback={p.onRollback}
      />
    </div>
  );
}
