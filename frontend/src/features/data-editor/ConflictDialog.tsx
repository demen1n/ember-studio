import { isBlobRef } from '../results/blob';
import type { Conflict } from './conflicts';
import { param } from './model';

interface ConflictDialogProps {
  conflicts: Conflict[];
  onResolve: (c: Conflict, mine: boolean) => void;
  onClose: () => void;
}

function Value({ v }: { v: unknown }) {
  const text = param(v);
  if (text === null) return <span className="muted">&lt;null&gt;</span>;
  return <div className="conflict-value">{text}</div>;
}

// ConflictDialog shows the rows that somebody changed since they were read,
// and asks whose values to keep. The save is to be repeated afterwards.
export function ConflictDialog({ conflicts, onResolve, onClose }: ConflictDialogProps) {
  if (conflicts.length === 0) return null;
  return (
    <div
      className="modal-backdrop"
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return;
        e.stopPropagation();
        onClose();
      }}
    >
      <div className="modal conflict-modal" role="alertdialog" aria-labelledby="conflict-title">
        <h2 id="conflict-title">Строки уже изменил кто-то другой</h2>
        <div>
          Ничего не сохранено. Выберите, какие значения оставить, и нажмите «Сохранить» ещё раз.
        </div>
        <div className="conflict-list">
          {conflicts.map((c) => (
            <section key={c.rowId}>
              <div className="conflict-head">
                <strong>{c.title}</strong>
                {c.deleted && <span className="muted">строка помечена на удаление</span>}
                <span className="grow" />
                <button
                  type="button"
                  onClick={() => {
                    onResolve(c, true);
                  }}
                >
                  {c.deleted ? 'Всё равно удалить' : 'Оставить моё'}
                </button>
                <button
                  type="button"
                  onClick={() => {
                    onResolve(c, false);
                  }}
                >
                  {c.deleted ? 'Не удалять' : 'Взять из базы'}
                </button>
              </div>
              <table>
                <thead>
                  <tr>
                    <th>Столбец</th>
                    <th>Было при чтении</th>
                    <th>Сейчас в базе</th>
                    {!c.deleted && <th>Моё</th>}
                  </tr>
                </thead>
                <tbody>
                  {c.cells.map((x) => (
                    <tr key={x.col}>
                      <td>{x.name}</td>
                      <td>
                        <Value v={isBlobRef(x.was) ? `${x.was.preview ?? ''}…` : x.was} />
                      </td>
                      <td>
                        <Value v={x.now} />
                      </td>
                      {!c.deleted && (
                        <td>
                          <Value v={x.mine} />
                        </td>
                      )}
                    </tr>
                  ))}
                </tbody>
              </table>
            </section>
          ))}
        </div>
        <div className="actions">
          <span className="grow" />
          <button type="button" onClick={onClose} autoFocus>
            Решить позже
          </button>
        </div>
      </div>
    </div>
  );
}
