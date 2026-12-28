import { useRef, useState } from 'react';
import { Modal } from '../../shared/Modal';

import { errorText } from '../../shared/errors';
import { CancelExtract, ExtractSchema } from '../../wailsjs/go/api/App';
import { api } from '../../wailsjs/go/models';

interface ExtractDialogProps {
  connId: string;
  name: string; // of the connection
  onScript: (text: string) => void;
  onClose: () => void;
}

// ExtractDialog makes the script of the whole database: a file or a tab.
export function ExtractDialog({ connId, name, onScript, onClose }: ExtractDialogProps) {
  const [grants, setGrants] = useState(true);
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const [saved, setSaved] = useState<{ path: string; warnings: string[] }>();
  const runId = useRef('');

  const extract = (toFile: boolean) => {
    runId.current = `e${crypto.randomUUID().slice(0, 8)}`;
    setRunning(true);
    setError('');
    ExtractSchema(runId.current, connId, new api.ExtractOptions({ grants, toFile }))
      .then(
        (r) => {
          if (r.path) {
            setSaved(r);
          } else if (r.text) {
            onScript(r.text);
            onClose();
          }
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      )
      .finally(() => {
        setRunning(false);
      });
  };

  if (saved) {
    return (
      <Modal title="Структура сохранена" onClose={onClose}>
        <div className="extract-path">{saved.path}</div>
        {saved.warnings.length > 0 && (
          <ul className="te-warnings">
            {saved.warnings.map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        )}
        <div className="actions">
          <span className="grow" />
          <button type="button" className="primary" onClick={onClose} autoFocus>
            Закрыть
          </button>
        </div>
      </Modal>
    );
  }
  return (
    <Modal
      title={<>Извлечь структуру «{name}»</>}
      className="grant-options"
      onClose={running ? undefined : onClose}
    >
      <div className="muted">
        Скрипт создаёт все объекты в пустой базе. Данные и значения генераторов в него не входят.
      </div>
      <label className="check">
        <input
          type="checkbox"
          checked={grants}
          disabled={running}
          onChange={(e) => {
            setGrants(e.target.checked);
          }}
        />
        Права (GRANT)
      </label>
      {running && <div className="muted">Чтение структуры…</div>}
      {error && (
        <div className="te-blocked" role="alert">
          {error}
        </div>
      )}
      <div className="actions">
        <span className="grow" />
        <button
          type="button"
          className="primary"
          disabled={running}
          onClick={() => {
            extract(true);
          }}
        >
          В файл…
        </button>
        <button
          type="button"
          disabled={running}
          onClick={() => {
            extract(false);
          }}
        >
          Во вкладку
        </button>
        <button
          type="button"
          onClick={() => {
            if (running) void CancelExtract(runId.current);
            else onClose();
          }}
        >
          {running ? 'Прервать' : 'Отмена'}
        </button>
      </div>
    </Modal>
  );
}
