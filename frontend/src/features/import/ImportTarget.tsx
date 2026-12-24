import { EmptyState } from '../../shared/EmptyState';
import { useMemo, useState } from 'react';

import { TableEditorInfo } from '../../wailsjs/go/api/App';
import { LoadError } from '../../shared/LoadError';
import { useLoaded } from '../../shared/useLoaded';

interface ImportTargetProps {
  connId: string;
  onPick: (table: string) => void;
}

// ImportTarget asks for the table to load data into, when the import was not
// started from a table.
export function ImportTarget({ connId, onPick }: ImportTargetProps) {
  const {
    value: info,
    error,
    busy,
    retry,
  } = useLoaded(connId, connId, () => TableEditorInfo(connId));
  const [filter, setFilter] = useState('');

  const shown = useMemo(() => {
    const f = filter.trim().toUpperCase();
    return (info?.tables ?? []).filter((t) => t.toUpperCase().includes(f));
  }, [info, filter]);

  if (error) return <LoadError error={error} busy={busy} onRetry={retry} />;
  if (!info) return <EmptyState />;
  return (
    <div className="import-target">
      <strong>В какую таблицу загрузить данные?</strong>
      <input
        type="search"
        autoFocus
        placeholder="Имя таблицы"
        value={filter}
        onChange={(e) => {
          setFilter(e.target.value);
        }}
        onKeyDown={(e) => {
          if (e.key === 'Enter' && shown[0] !== undefined) onPick(shown[0]);
        }}
      />
      <div className="import-target-list">
        {shown.map((t) => (
          <button
            key={t}
            type="button"
            onClick={() => {
              onPick(t);
            }}
          >
            {t}
          </button>
        ))}
        {shown.length === 0 && <span className="muted">Таблиц не найдено</span>}
      </div>
    </div>
  );
}
