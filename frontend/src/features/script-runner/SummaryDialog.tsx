import type { api } from '../../wailsjs/go/models';

interface SummaryDialogProps {
  plan: api.ScriptPlan;
  onRun: () => void;
  onCancel: () => void;
}

// SummaryDialog asks before a script runs on a production server.
export function SummaryDialog({ plan, onRun, onCancel }: SummaryDialogProps) {
  const s = plan.summary;
  return (
    <div className="modal-backdrop">
      <div className="modal">
        <h2>Выполнить скрипт на PROD?</h2>
        <div>
          Операторов: <strong>{s.statements}</strong>
          {s.other > 0 && <> · прочих (DML и др.): {s.other}</>}
          {s.commits > 0 && <> · COMMIT: {s.commits}</>}
          {s.rollbacks > 0 && <> · ROLLBACK: {s.rollbacks}</>}
        </div>
        {s.ddl.length > 0 ? (
          <table className="summary-table">
            <tbody>
              {s.ddl.map((d) => (
                <tr key={`${d.op} ${d.object}`} className={d.op === 'DROP' ? 'danger-row' : ''}>
                  <td>{d.op}</td>
                  <td>{d.object}</td>
                  <td>{d.count}</td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <div className="muted">Изменений метаданных нет.</div>
        )}
        {s.unsupported > 0 && (
          <div className="warn-banner">
            Команд isql, которые не выполняются: {s.unsupported}. В режиме «стоп на ошибке» скрипт
            остановится на первой.
          </div>
        )}
        <div className="actions">
          <span className="grow" />
          <button type="button" className="danger" onClick={onRun}>
            Выполнить
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
