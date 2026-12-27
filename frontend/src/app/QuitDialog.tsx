import { asEnv, envLabel } from '../features/connections/env';
import { type ConnLosses, lossText } from '../features/workspace/tabState';

interface QuitDialogProps {
  losses: ConnLosses[];
  onShow: (connId: string, docId: string) => void;
  onAccept: () => void;
  onCancel: () => void;
}

// QuitDialog asks before closing the program loses work, and leads to it.
export function QuitDialog({ losses, onShow, onAccept, onCancel }: QuitDialogProps) {
  return (
    <div className="modal-backdrop">
      <div className="modal" role="alertdialog" aria-labelledby="quit-title">
        <h2 id="quit-title">Закрыть Ember Studio?</h2>
        {losses.length === 0 ? (
          <div>Незавершённой работы не осталось.</div>
        ) : (
          <>
            <div>
              Незакоммиченные транзакции будут откачены, несохранённые правки пропадут,
              выполняющиеся запросы, скрипты и загрузки остановятся.
            </div>
            <div className="quit-losses">
              {losses.map((c) => {
                const env = asEnv(c.env);
                return (
                  <section key={c.connId}>
                    <strong>{c.name}</strong>{' '}
                    <span className={`env-badge env-${env}`}>{envLabel[env]}</span>
                    <ul>
                      {c.tabs.map((t) => (
                        <li key={t.docId}>
                          <button
                            type="button"
                            className="link"
                            title="Перейти к вкладке"
                            onClick={() => {
                              onShow(c.connId, t.docId);
                            }}
                          >
                            {t.title}
                          </button>{' '}
                          <span className="muted">
                            {t.losses.map((l) => lossText[l]).join(', ')}
                          </span>
                        </li>
                      ))}
                    </ul>
                  </section>
                );
              })}
            </div>
          </>
        )}
        <div className="actions">
          <span className="grow" />
          <button type="button" className="danger" onClick={onAccept}>
            Закрыть программу
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
