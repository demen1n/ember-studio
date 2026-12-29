import type { ColDef, RowClassRules } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { useEffect, useMemo, useState } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { ClearHistory, History } from '../../wailsjs/go/api/App';
import type { config } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { Modal } from '../../shared/Modal';
import { statTerms } from '../../shared/statTerms';

// Constants: a new object on a render makes the grid build its columns again.
const defaultColDef = { resizable: true, sortable: true };
const rowSelection = { mode: 'singleRow', checkboxes: false, enableClickSelection: true } as const;

interface HistoryViewProps {
  profileId: string;
  revision: number; // grows after every run
  onPick: (sql: string) => void; // put the statement into the editor
  onPlan: (sql: string) => void;
}

type Entry = config.HistoryEntry;

const num = (
  get: (e: Entry) => number | undefined,
  header: string,
  tip: string,
): ColDef<Entry> => ({
  headerName: header,
  headerTooltip: tip,
  valueGetter: (p) => (p.data ? get(p.data) : undefined),
  valueFormatter: (p) => (typeof p.value === 'number' ? p.value.toLocaleString('ru-RU') : ''),
  type: 'rightAligned',
  width: 96,
});

const firstLine = (sql: string) => sql.trim().split('\n', 1)[0] ?? '';

// HistoryView lists the statements of the profile, newest first, with the
// work each did on the server; a statement without index reads stands out.
export function HistoryView({ profileId, revision, onPick, onPlan }: HistoryViewProps) {
  const gridTheme = useGridTheme();
  const [q, setQ] = useState('');
  const [items, setItems] = useState<Entry[]>([]);
  const [error, setError] = useState('');
  const [selected, setSelected] = useState<Entry>();
  const [clearing, setClearing] = useState(false); // asks to confirm
  const [clears, setClears] = useState(0);

  useEffect(() => {
    const t = window.setTimeout(() => {
      History(profileId, q).then(
        (list) => {
          setItems(list);
          setError('');
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      );
    }, 150);
    return () => {
      window.clearTimeout(t);
    };
  }, [profileId, q, revision, clears]);

  const clear = () => {
    setClearing(false);
    ClearHistory(profileId).then(
      () => {
        setSelected(undefined);
        setClears((n) => n + 1);
      },
      (e: unknown) => {
        setError(errorText(e));
      },
    );
  };

  const columns = useMemo<ColDef<Entry>[]>(
    () => [
      {
        headerName: 'Оператор',
        valueGetter: (p) => (p.data ? firstLine(p.data.sql) : ''),
        flex: 1,
        minWidth: 240,
      },
      {
        headerName: 'Время',
        valueGetter: (p) => (p.data ? new Date(p.data.time as string) : undefined),
        valueFormatter: (p) => (p.value instanceof Date ? p.value.toLocaleString() : ''),
        width: 150,
      },
      num((e) => e.elapsedMs, 'мс', 'Время выполнения с первой страницей результата'),
      num((e) => (e.rows >= 0 ? e.rows : undefined), 'Строк', 'Затронуто или прочитано строк'),
      num((e) => e.stats?.idxReads, statTerms.idxReads.title, statTerms.idxReads.hint),
      num((e) => e.stats?.seqReads, statTerms.seqReads.title, statTerms.seqReads.hint),
      num((e) => e.stats?.inserts, statTerms.inserts.title, statTerms.inserts.hint),
      num((e) => e.stats?.updates, statTerms.updates.title, statTerms.updates.hint),
      num((e) => e.stats?.deletes, statTerms.deletes.title, statTerms.deletes.hint),
      num((e) => e.stats?.reads, statTerms.reads.title, statTerms.reads.hint),
      num((e) => e.stats?.writes, statTerms.writes.title, statTerms.writes.hint),
      num((e) => e.stats?.fetches, statTerms.fetches.title, statTerms.fetches.hint),
      num((e) => e.stats?.marks, statTerms.marks.title, statTerms.marks.hint),
    ],
    [],
  );

  const rowClassRules = useMemo<RowClassRules<Entry>>(
    () => ({
      'row-failed': (p) => !!p.data?.error,
      'row-natural': (p) => (p.data?.stats?.seqReads ?? 0) > 0,
    }),
    [],
  );

  return (
    <div className="history-view">
      <div className="history-filter">
        <input
          placeholder="Фильтр по тексту"
          value={q}
          onChange={(e) => {
            setQ(e.target.value);
          }}
        />
        {error && <span className="status-error">{error}</span>}
        <span className="grow" />
        <button
          type="button"
          disabled={items.length === 0}
          title="Удалить всю историю запросов этого подключения"
          onClick={() => {
            setClearing(true);
          }}
        >
          Очистить…
        </button>
      </div>
      <div className="history-grid">
        <AgGridReact<Entry>
          localeText={gridLocale}
          theme={gridTheme}
          columnDefs={columns}
          rowData={items}
          defaultColDef={defaultColDef}
          rowClassRules={rowClassRules}
          rowSelection={rowSelection}
          onSelectionChanged={(e) => {
            setSelected(e.api.getSelectedRows()[0]);
          }}
          onRowDoubleClicked={(e) => {
            if (e.data) onPick(e.data.sql);
          }}
        />
      </div>
      {selected && (
        <div className="history-detail">
          <div className="flat history-actions">
            <button
              type="button"
              onClick={() => {
                onPick(selected.sql);
              }}
            >
              В редактор
            </button>
            <button
              type="button"
              title="План в текущей транзакции вкладки"
              onClick={() => {
                onPlan(selected.sql);
              }}
            >
              План
            </button>
            {selected.error && <span className="status-error">{selected.error}</span>}
          </div>
          <pre>{selected.sql}</pre>
        </div>
      )}
      {clearing && (
        <Modal
          title="Очистить историю запросов?"
          alert
          onClose={() => {
            setClearing(false);
          }}
        >
          <div>
            Все запросы этого подключения будут удалены из истории, не только найденные фильтром.
            Вернуть их будет нельзя.
          </div>
          <div className="actions">
            <span className="grow" />
            <button type="button" className="danger" onClick={clear}>
              Очистить
            </button>
            <button
              type="button"
              autoFocus
              onClick={() => {
                setClearing(false);
              }}
            >
              Отмена
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}
