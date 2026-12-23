import { EmptyState } from '../../shared/EmptyState';
import { useEffect, useMemo, useState } from 'react';

import { TableEditorInfo } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';

interface ImportTargetProps {
  connId: string;
  onPick: (table: string) => void;
}

// ImportTarget asks for the table to load data into, when the import was not
// started from a table.
export function ImportTarget({ connId, onPick }: ImportTargetProps) {
  const [tables, setTables] = useState<string[]>();
  const [error, setError] = useState('');
  const [filter, setFilter] = useState('');

  useEffect(() => {
    TableEditorInfo(connId).then(
      (i) => {
        setTables(i.tables);
      },
      (e: unknown) => {
        setError(errorText(e));
      },
    );
  }, [connId]);

  const shown = useMemo(() => {
    const f = filter.trim().toUpperCase();
    return (tables ?? []).filter((t) => t.toUpperCase().includes(f));
  }, [tables, filter]);

  if (error) return <div className="tree-error">{error}</div>;
  if (!tables) return <EmptyState />;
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
