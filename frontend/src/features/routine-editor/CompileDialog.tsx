import { DiffView } from '../../shared/DiffView';
import type { meta } from '../../wailsjs/go/models';
import type { TriggerView } from '../../app/settings';
import { routineText, viewOf } from './source';
import type { Review } from './useRoutine';

interface CompileDialogProps {
  review: Review;
  edited: string;
  view: TriggerView; // of the edited text: the server version is shown the same way
  onCompile: () => void;
  onTakeServer: (r: meta.Routine) => void;
  onCancel: () => void;
}

// CompileDialog shows the difference with the server version before a
// compile and warns when somebody changed the object meanwhile.
export function CompileDialog({
  review,
  edited,
  view,
  onCompile,
  onTakeServer,
  onCancel,
}: CompileDialogProps) {
  const { server, changed, plan } = review;
  const original = server ? routineText(viewOf(server, view)) : '';
  return (
    <div className="modal-backdrop">
      <div className="modal modal-wide">
        <h2>Компилировать?</h2>
        {changed && (
          <div className="warn-banner">
            {server
              ? 'Объект изменили на сервере после открытия. Слева — текущая версия на сервере: компиляция её перезапишет.'
              : 'Объект удалили на сервере после открытия. Компиляция создаст его заново.'}
          </div>
        )}
        <div className="diff-labels muted">
          <span>На сервере</span>
          <span>В редакторе</span>
        </div>
        <div className="diff-view">
          <DiffView original={original} modified={edited} />
        </div>
        {plan?.create && (
          <div className="warn-banner">
            В базе нет таблицы истории версий. Перед компиляцией она будет создана отдельной
            транзакцией, как в IBExpert, и останется, даже если компиляция не пройдёт.
          </div>
        )}
        {plan && (
          <details className="compile-history" open={plan.create}>
            <summary>
              {plan.create
                ? 'Что будет выполнено для истории версий'
                : 'Версия запишется в IBE$VERSION_HISTORY вместе с компиляцией'}
            </summary>
            <pre>{plan.sql}</pre>
          </details>
        )}
        {!plan && (
          <div className="muted">
            Таблицу истории версий проверить не удалось: если записать версию в базу не выйдет, она
            останется на этом компьютере.
          </div>
        )}
        <div className="actions">
          {changed && server && (
            <button
              type="button"
              onClick={() => {
                onTakeServer(server);
              }}
            >
              Взять версию с сервера
            </button>
          )}
          <span className="grow" />
          <button type="button" className="primary" onClick={onCompile}>
            Компилировать
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
