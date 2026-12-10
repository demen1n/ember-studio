import { useEffect, useState } from 'react';

import { History } from '../../wailsjs/go/api/App';
import type { config } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';

interface HistoryPanelProps {
  profileId: string;
  revision: number; // grows after every run
  onPick: (sql: string) => void;
}

export function HistoryPanel({ profileId, revision, onPick }: HistoryPanelProps) {
  const [q, setQ] = useState('');
  const [items, setItems] = useState<config.HistoryEntry[]>([]);
  const [error, setError] = useState('');

  useEffect(() => {
    const t = window.setTimeout(() => {
      History(profileId, q).then(setItems, (e: unknown) => {
        setError(errorText(e));
      });
    }, 150);
    return () => {
      window.clearTimeout(t);
    };
  }, [profileId, q, revision]);

  return (
    <div className="history">
      <input
        placeholder="Поиск в истории"
        value={q}
        onChange={(e) => {
          setQ(e.target.value);
        }}
      />
      {error && <div className="tree-error">{error}</div>}
      <ul>
        {items.map((h, i) => (
          <li
            key={i}
            className={h.error ? 'failed' : ''}
            title={h.error ?? 'Двойной клик — вставить в редактор'}
            onDoubleClick={() => {
              onPick(h.sql);
            }}
          >
            <div className="muted">
              {new Date(h.time as string).toLocaleString()} · {h.elapsedMs} мс
              {h.rows >= 0 && ` · строк: ${String(h.rows)}`}
            </div>
            <pre>{h.sql}</pre>
          </li>
        ))}
      </ul>
    </div>
  );
}
