import { useEffect, useState } from 'react';

import { report } from '../../shared/report';
import { PreviousCrash } from '../../wailsjs/go/api/App';
import { openPage } from './openPage';

// CrashBanner tells at the start that the previous run crashed. The core
// answers once, so a reload of the window does not repeat it.
export function CrashBanner({ onLogs }: { onLogs: () => void }) {
  const [at, setAt] = useState('');
  useEffect(() => {
    PreviousCrash().then(
      (time) => {
        if (time) setAt(time); // the second answer of a strict mode is empty
      },
      (e: unknown) => {
        report('previous crash', e);
      },
    );
  }, []);
  if (!at) return null;
  return (
    <div className="error-banner" role="alert">
      <span className="error-banner-text">
        В прошлый раз программа аварийно завершилась ({new Date(at).toLocaleString('ru-RU')}). Отчёт
        лежит в папке с логами, файл crash-….log. Перед отправкой просмотрите его: в нём могут быть
        данные из базы.
      </span>
      <button type="button" onClick={onLogs}>
        Папка с логами
      </button>
      <button
        type="button"
        onClick={() => {
          openPage('issue');
        }}
      >
        Сообщить…
      </button>
      <button
        type="button"
        onClick={() => {
          setAt('');
        }}
      >
        Скрыть
      </button>
    </div>
  );
}
