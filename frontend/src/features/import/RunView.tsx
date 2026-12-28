import { formatMs } from './model';
import { ErrorBanner } from '../../shared/ErrorBanner';
import type { Run } from './useImport';

interface RunViewProps {
  run: Run;
  columns: string[];
  onCancel: () => void;
  onSaveReport: () => void;
  onClose: () => void;
}

// RunView follows a load and shows its result and failed rows.
export function RunView({ run, columns, onCancel, onSaveReport, onClose }: RunViewProps) {
  const { counts, done } = run;
  return (
    <div className="te-columns">
      <div className="import-step">
        <strong>{run.dryRun ? 'Пробный прогон' : 'Загрузка'}</strong>
        <span>прочитано {counts.read}</span>
        <span className="status-ok">загружено {counts.loaded}</span>
        <span className={counts.failed > 0 ? 'status-error' : ''}>ошибок {counts.failed}</span>
        {run.running && (
          <button type="button" onClick={onCancel}>
            Остановить
          </button>
        )}
        {!run.running && (
          <button type="button" onClick={onClose}>
            Назад к настройкам
          </button>
        )}
      </div>
      {run.error !== '' && <ErrorBanner text={run.error} />}
      {done && <Summary run={run} />}
      {done && done.kept > 0 && (
        <>
          <div className="import-step">
            <button type="button" onClick={onSaveReport}>
              Сохранить отчёт CSV…
            </button>
            {run.report !== '' && <span className="muted">Сохранён: {run.report}</span>}
            {done.kept > done.errors.length && (
              <span className="muted">
                показаны первые {done.errors.length} из {done.kept}
              </span>
            )}
          </div>
          <div className="te-scroll">
            <table className="te-grid">
              <thead>
                <tr>
                  <th>Строка</th>
                  <th>Ошибка</th>
                  {columns.map((c, i) => (
                    <th key={i}>{c}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {done.errors.map((e) => (
                  <tr key={e.line}>
                    <td>{e.line}</td>
                    <td className="status-error">{e.error}</td>
                    {columns.map((_, i) => (
                      <td key={i}>{e.values[i] ?? ''}</td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}

function Summary({ run }: { run: Run }) {
  const d = run.done;
  if (!d) return null;
  let text: string;
  if (d.unknown) {
    text = `Загрузка прервана. ${d.error}. Точно зафиксировано строк: ${String(d.committed)}, под вопросом: ${String(d.unknownRows)}.`;
    if (d.cleared === 0) text += ' Очищена ли таблица перед загрузкой, тоже неизвестно.';
  } else if (d.canceled) {
    text = `Остановлено. Зафиксировано строк: ${String(d.committed)}, незафиксированная пачка отменена.`;
  } else if (d.error !== '') {
    text = `Загрузка прервана: ${d.error}. Зафиксировано строк: ${String(d.committed)}.`;
  } else if (d.dryRun) {
    text = `Пробный прогон завершён, всё откачено: прошли бы ${String(d.loaded)} строк.`;
    if (d.cleared >= 0) text += ` Очистка удалила бы строк: ${String(d.cleared)}.`;
  } else {
    text = `Готово: загружено и зафиксировано ${String(d.committed)} строк.`;
    if (d.cleared >= 0) text += ` Перед загрузкой удалено строк: ${String(d.cleared)}.`;
  }
  if (
    !d.dryRun &&
    !(d.unknown && d.cleared === 0) &&
    (d.canceled || d.error !== '') &&
    d.cleared >= 0
  ) {
    text +=
      d.cleared > 0
        ? ` Очистка таблицы зафиксирована: удалено строк ${String(d.cleared)}.`
        : ' Строки таблицы не удалены.';
  }
  return (
    <div className={d.error !== '' ? 'error-banner' : 'warn-banner'}>
      {text} Время: {formatMs(d.elapsedMs)}.
    </div>
  );
}
