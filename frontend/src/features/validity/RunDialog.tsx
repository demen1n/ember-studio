import { LoadError } from '../../shared/LoadError';
import { useLoaded } from '../../shared/useLoaded';
import { RecompileScript } from '../../wailsjs/go/api/App';
import type { Row } from './model';
import { refs } from './useValidity';

// A long script is not read to the end anyway.
const maxShown = 200;

interface RunDialogProps {
  connId: string;
  rows: Row[];
  check: boolean;
  prod: boolean;
  onRun: () => void;
  onCancel: () => void;
}

// RunDialog shows what a run will do before it starts.
export function RunDialog({ connId, rows, check, prod, onRun, onCancel }: RunDialogProps) {
  const script = useLoaded(connId, check ? '' : connId, () => RecompileScript(connId, refs(rows)));
  const { value } = script;
  const verb = check ? 'Проверить' : 'Перекомпилировать';
  return (
    <div className="modal-backdrop">
      <div className="modal" role="alertdialog" aria-labelledby="recompile-title">
        <h2 id="recompile-title">
          {verb} объектов: {rows.length}?
        </h2>
        <div className="muted">
          {check
            ? 'Каждый объект компилируется на сервере в своей транзакции, и она откатывается. Триггеры на изменение метаданных, если они есть, сработают.'
            : 'Исходный текст не меняется. Каждый объект компилируется своей транзакцией, ошибка в одном не останавливает остальные.'}
        </div>
        {script.error && (
          <LoadError error={script.error} busy={script.busy} onRetry={script.retry} />
        )}
        {!check && !value && !script.error && <div className="muted">Загрузка…</div>}
        {value && value.length > 0 && (
          <div className="te-script">
            {value.slice(0, maxShown).map((sql, i) => (
              <div key={i} className="stmt">
                <pre>{sql}</pre>
              </div>
            ))}
          </div>
        )}
        {value && value.length > maxShown && (
          <div className="muted">и ещё {value.length - maxShown}</div>
        )}
        {value?.length === 0 && (
          <div className="muted">Компилировать нечего: нет исходного текста.</div>
        )}
        {prod && <strong>Подключение PROD.</strong>}
        <div className="actions">
          <span className="grow" />
          <button
            type="button"
            className="primary"
            disabled={!check && !value?.length}
            onClick={onRun}
          >
            {verb}
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
