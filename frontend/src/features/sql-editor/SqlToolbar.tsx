import type { TxView } from './useSqlRunner';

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
  onPlan: () => void;
}

export function SqlToolbar(p: SqlToolbarProps) {
  return (
    <div className="sql-toolbar">
      <button
        type="button"
        className="primary"
        disabled={p.running || p.locked}
        onClick={p.onRun}
        title="Ctrl+Enter"
      >
        ▶ Выполнить
      </button>
      <button
        type="button"
        disabled={p.scriptRunning}
        onClick={p.onRunScript}
        title="F9: весь текст как скрипт, в отдельной транзакции"
      >
        ▶▶ Скрипт
      </button>
      <button type="button" disabled={!p.running} onClick={p.onCancel}>
        ■ Прервать
      </button>
      <button
        type="button"
        disabled={p.running || p.locked}
        onClick={p.onPlan}
        title="План оператора под курсором без выполнения"
      >
        План
      </button>
      <span className="sep" />
      <button
        type="button"
        disabled={!p.tx.active || p.running || p.locked}
        onClick={p.onCommit}
        title="Ctrl+Alt+C"
      >
        Commit
      </button>
      <button
        type="button"
        disabled={!p.tx.active || p.running || p.locked}
        onClick={p.onRollback}
        title="Ctrl+Alt+R"
      >
        Rollback
      </button>
      <span className={`tx-state${p.tx.dirty ? ' dirty' : ''}`}>
        {!p.tx.active && 'нет транзакции'}
        {p.tx.active && !p.tx.dirty && 'транзакция открыта'}
        {p.tx.dirty && '● есть незакоммиченные изменения'}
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
        История
      </button>
    </div>
  );
}
