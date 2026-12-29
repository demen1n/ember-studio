import { useEffect, useState } from 'react';

import { errorText } from '../../shared/errors';
import { Modal } from '../../shared/Modal';
import { About, CheckUpdate } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import { aboutRows, aboutText, updateText } from './model';
import { openPage } from './openPage';

type Update =
  | { state: 'none' }
  | { state: 'asking' }
  | { state: 'known'; info: api.UpdateCheck }
  | { state: 'failed'; error: string };

function UpdateState({ update }: { update: Update }) {
  if (update.state === 'none') {
    return (
      <span className="muted">
        Программа спросит GitHub о последней версии. Сама она этого не делает.
      </span>
    );
  }
  if (update.state === 'asking') return <span className="muted">Проверяю…</span>;
  if (update.state === 'failed') return <span className="status-error">{update.error}</span>;
  return <span>{updateText(update.info)}</span>;
}

interface AboutDialogProps {
  onLogs: () => void;
  onClose: () => void;
}

// AboutDialog tells what a report of a fault needs, and asks for a new
// version when the user wants it.
export function AboutDialog({ onLogs, onClose }: AboutDialogProps) {
  const [info, setInfo] = useState<api.About>();
  const [error, setError] = useState('');
  const [copied, setCopied] = useState(false);
  const [update, setUpdate] = useState<Update>({ state: 'none' });

  useEffect(() => {
    About().then(setInfo, (e: unknown) => {
      setError(errorText(e));
    });
  }, []);

  const check = () => {
    setUpdate({ state: 'asking' });
    CheckUpdate().then(
      (answer) => {
        setUpdate({ state: 'known', info: answer });
      },
      (e: unknown) => {
        setUpdate({ state: 'failed', error: errorText(e) });
      },
    );
  };
  // Also when GitHub did not answer: the browser may have a way to it.
  const toReleases =
    update.state === 'failed' ||
    (update.state === 'known' && (update.info.newer || !update.info.known));

  return (
    <Modal title="Ember Studio" className="about" onClose={onClose}>
      <div className="muted">IDE для разработчиков на Firebird. Лицензия MIT.</div>
      {error && <div className="status-error">{error}</div>}
      {info && (
        <dl>
          {aboutRows(info).map(([name, value]) => (
            <div key={name}>
              <dt>{name}</dt>
              <dd>{value}</dd>
            </div>
          ))}
        </dl>
      )}
      <div className="about-row">
        <button
          type="button"
          disabled={!info}
          title="Для сообщения об ошибке. Имён, адресов и данных из баз здесь нет"
          onClick={() => {
            if (!info) return;
            void ClipboardSetText(aboutText(info)).then(setCopied);
          }}
        >
          {copied ? 'Скопировано' : 'Копировать сведения'}
        </button>
        <button
          type="button"
          onClick={() => {
            openPage('issue');
          }}
        >
          Сообщить об ошибке…
        </button>
        <button type="button" onClick={onLogs}>
          Папка с логами
        </button>
      </div>
      <div className="about-update" role="status">
        <UpdateState update={update} />
      </div>
      <div className="actions">
        <button type="button" disabled={update.state === 'asking'} onClick={check}>
          Проверить новую версию
        </button>
        {toReleases && (
          <button
            type="button"
            onClick={() => {
              openPage('releases');
            }}
          >
            Страница загрузки…
          </button>
        )}
        <span className="grow" />
        <button type="button" className="primary" autoFocus onClick={onClose}>
          Закрыть
        </button>
      </div>
    </Modal>
  );
}
