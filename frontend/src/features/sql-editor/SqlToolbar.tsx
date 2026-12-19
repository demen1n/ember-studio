import type { TxView } from './useSqlRunner';
import { Icon } from '../../shared/Icon';

interface SqlToolbarProps {
  running: boolean;
  locked: boolean; // another query tab of the editor is running
  tx: TxView;
  canExport: boolean;
  historyOpen: boolean;
  onRun: () => void;
  onRunScript: () => void;
  scriptRunning: boolean;
  onCancel: () => void;
  onCommit: () => void;
  onRollback: () => void;
  onExport: (format: 'csv' | 'xlsx') => void;
  onHistory: () => void;
  onPrepare: () => void;
}

export function SqlToolbar(p: SqlToolbarProps) {
  return (
    <div className="sql-toolbar">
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
        disabled={p.running || p.locked}
        onClick={p.onPrepare}
        title="Ctrl+F9: проверить оператор на сервере и показать план, не выполняя"
      >
        <Icon name="prepare" />
        Подготовить
      </button>
      <button
        type="button"
        disabled={p.scriptRunning}
        onClick={p.onRunScript}
        title="Ctrl+Shift+Enter: весь текст как скрипт, в отдельной транзакции"
      >
        <Icon name="script" />
        Скрипт
      </button>
      <button
        type="button"
        disabled={!p.running}
        onClick={p.onCancel}
        title="Прервать выполнение"
        aria-label="Прервать"
      >
        <Icon name="stop" />
      </button>
      <span className="sep" />
      <button
        type="button"
        disabled={!p.tx.active || p.running || p.locked}
        className={p.tx.dirty ? 'pending' : ''}
        onClick={p.onCommit}
        title="Ctrl+Alt+C"
      >
        <Icon name="commit" />
        Commit
      </button>
      <button
        type="button"
        disabled={!p.tx.active || p.running || p.locked}
        onClick={p.onRollback}
        title="Ctrl+Alt+R"
      >
        <Icon name="rollback" />
        Rollback
      </button>
      <span
        className={`tx-state${p.tx.dirty ? ' dirty' : ''}`}
        title={p.tx.dirty ? 'Есть незакоммиченные изменения' : undefined}
      >
        {!p.tx.active && 'нет транзакции'}
        {p.tx.active && !p.tx.dirty && 'транзакция открыта'}
        {p.tx.dirty && 'не закоммичено'}
      </span>
      <span className="grow" />
      <button
        type="button"
        disabled={!p.canExport}
        onClick={() => {
          p.onExport('csv');
        }}
      >
        CSV
      </button>
      <button
        type="button"
        disabled={!p.canExport}
        onClick={() => {
          p.onExport('xlsx');
        }}
      >
        XLSX
      </button>
      <button type="button" className={p.historyOpen ? 'active' : ''} onClick={p.onHistory}>
        <Icon name="history" />
        История
      </button>
    </div>
  );
}
