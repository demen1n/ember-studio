import type { PlanView } from './usePlan';

interface PlanPanelProps {
  view?: PlanView;
  detailed: boolean;
  onDetailed: (v: boolean) => void;
}

export function PlanPanel({ view, detailed, onDetailed }: PlanPanelProps) {
  return (
    <div className="plan-panel">
      <label className="plan-mode">
        <input
          type="checkbox"
          checked={detailed}
          onChange={(e) => {
            onDetailed(e.target.checked);
          }}
        />
        подробный план (Firebird 3+)
      </label>
      {!view && (
        <div className="muted">
          Выполните оператор или нажмите «Подготовить» (Ctrl+F9), чтобы увидеть план без выполнения.
        </div>
      )}
      {view?.loading && <div className="muted">Запрос плана…</div>}
      {view?.message && <div className="muted">{view.message}</div>}
      {view?.error && (
        <div className="sql-error">
          <div className="codes">
            SQLCODE {view.error.sqlCode} · GDSCODE {view.error.gdsCode}
          </div>
          <pre>{view.error.message}</pre>
        </div>
      )}
      {view?.text && <pre className="plan-text">{view.text}</pre>}
    </div>
  );
}
