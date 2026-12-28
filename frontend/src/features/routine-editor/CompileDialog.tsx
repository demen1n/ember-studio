import { DiffView } from '../../shared/DiffView';
import { Modal } from '../../shared/Modal';
import type { meta } from '../../wailsjs/go/models';
import type { TriggerView } from '../../app/settings';
import { kindTitles } from '../object-editor/kindTitles';
import { routineText, viewOf } from './source';
import type { Review } from './useRoutine';

interface CompileDialogProps {
  connId: string;
  review: Review;
  edited: string;
  view: TriggerView; // of the edited text: the server version is shown the same way
  onCompile: () => void;
  onTakeServer: (r: meta.Routine) => void;
  onCancel: () => void;
}

// CompileDialog shows the difference with the server version before a
// compile and warns when somebody changed the object meanwhile, or when the
// name in the text belongs to another object.
export function CompileDialog({
  connId,
  review,
  edited,
  view,
  onCompile,
  onTakeServer,
  onCancel,
}: CompileDialogProps) {
  const { server, changed, plan, replaces } = review;
  const shown = replaces ?? server;
  const original = shown ? routineText(viewOf(shown, view)) : '';
  return (
    <Modal
      title={replaces ? 'Заменить существующий объект?' : 'Компилировать?'}
      alert
      className="modal-wide"
      onClose={onCancel}
    >
      {replaces && (
        <div className="warn-banner">
          Имя занято: в базе уже есть {kindTitles[replaces.kind] ?? 'объект'} <b>{replaces.name}</b>
          . Слева — текст этого объекта, компиляция его заменит. Чтобы сохранить его, отмените и
          дайте своему объекту другое имя.
        </div>
      )}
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
        <DiffView original={original} modified={edited} connId={connId} />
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
        <button type="button" className={replaces ? 'danger' : 'primary'} onClick={onCompile}>
          {replaces ? 'Заменить' : 'Компилировать'}
        </button>
        <button type="button" onClick={onCancel} autoFocus>
          Отмена
        </button>
      </div>
    </Modal>
  );
}
