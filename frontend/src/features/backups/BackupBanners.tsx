import { useEffect, useState } from 'react';

import { ErrorBanner } from '../../shared/ErrorBanner';
import { report } from '../../shared/report';
import { RestoreNews } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';

// BackupBanners tells what became of a restore at the start, and that the
// daily copy is not made: nobody would look for that by themselves.
export function BackupBanners({ onBackups }: { onBackups: () => void }) {
  const [news, setNews] = useState<api.RestoreNews>();
  const [failure, setFailure] = useState('');
  useEffect(() => {
    RestoreNews().then(
      (n) => {
        if (n.done || n.error) setNews(n); // the core answers once
      },
      (e: unknown) => {
        report('restore news', e);
      },
    );
    return EventsOn('backup:failed', setFailure);
  }, []);
  const hideNews = () => {
    setNews(undefined);
  };
  return (
    <>
      {news?.error && (
        <ErrorBanner
          text={`${news.done ? 'Данные восстановлены из копии не полностью' : 'Восстановить данные из копии не удалось'}: ${news.error}`}
          onHide={hideNews}
        />
      )}
      {news?.done && !news.error && (
        <div className="news-banner" role="status">
          <span className="grow">
            Данные восстановлены из резервной копии. То, что было до этого, сохранено отдельной
            копией.
          </span>
          <button type="button" onClick={onBackups}>
            Резервные копии…
          </button>
          <button type="button" onClick={hideNews}>
            Скрыть
          </button>
        </div>
      )}
      {failure && (
        <ErrorBanner
          text={`Резервная копия не сделана: ${failure}`}
          onHide={() => {
            setFailure('');
          }}
        />
      )}
    </>
  );
}
