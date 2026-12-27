import type { useActionHost } from './useActionHost';

interface ActionDialogProps {
  host: ReturnType<typeof useActionHost>;
  prod: boolean;
}

// ActionDialog shows what an action will run, then runs it.
export function ActionDialog({ host, prod }: ActionDialogProps) {
  const { asked, running, ready } = host;
  if (!asked) return null;
  const { action } = asked;
  const plan = asked.plan?.plan;
  const error = asked.error || host.startError;
  const total = plan?.statements.length ?? 0;
  const blocked = (plan?.blocked.length ?? 0) > 0;

  return (
    <div className="modal-backdrop">
      <div className="modal" role="alertdialog" aria-labelledby="action-title">
        <h2 id="action-title">{action.question}</h2>
        {!plan && !error && <div className="muted">Загрузка…</div>}
        {plan && total === 0 && <div className="muted">{action.empty ?? 'Делать нечего.'}</div>}
        {plan && blocked && <div className="te-blocked">Нельзя: {plan.blocked.join('; ')}</div>}
        {plan && total > 0 && (
          <div className="te-script">
            {plan.statements.map((s, i) => (
              <div key={i} className="stmt">
                <pre>{s.sql};</pre>
              </div>
            ))}
          </div>
        )}
        {plan && total > 1 && (
          <div className="muted">
            {plan.steps
              ? 'Операции подтверждаются по одной: если прервать, выполненные останутся.'
              : 'Все операции выполняются одной транзакцией.'}
          </div>
        )}
        {prod && <strong>Подключение PROD.</strong>}
        {running && (
          <div className="muted">
            Выполняется… {total > 1 && `${String(ready)} из ${String(total)}`}
          </div>
        )}
        {!running && error && (
          <div className="te-blocked" role="alert">
            {error}
          </div>
        )}
        <div className="actions">
          <span className="grow" />
          <button
            type="button"
            className="primary"
            disabled={running || blocked || total === 0}
            onClick={host.run}
          >
            {action.run}
          </button>
          <button type="button" onClick={host.cancel} autoFocus>
            {running ? 'Прервать' : 'Отмена'}
          </button>
        </div>
      </div>
    </div>
  );
}
