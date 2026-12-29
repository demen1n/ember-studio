import type { ColDef, RowClassRules } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { useEffect, useMemo, useState } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { ClearHistory, History } from '../../wailsjs/go/api/App';
import { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { rowsText } from '../results/numbers';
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

type Item = api.HistoryItem;
type Entry = Item['entry'];

const pageSize = 500;
const noFilter = { text: '', all: false, from: '', to: '', unique: false };

const num = (get: (e: Entry) => number | undefined, header: string, tip: string): ColDef<Item> => ({
  headerName: header,
  headerTooltip: tip,
  valueGetter: (p) => (p.data ? get(p.data.entry) : undefined),
  valueFormatter: (p) => (typeof p.value === 'number' ? p.value.toLocaleString('ru-RU') : ''),
  type: 'rightAligned',
  width: 96,
});

const firstLine = (sql: string) => sql.trim().split('\n', 1)[0] ?? '';

// HistoryView lists the statements of the profile, or of all of them, newest
// first, with the work each did on the server; a statement without index reads stands out.
export function HistoryView({ profileId, revision, onPick, onPlan }: HistoryViewProps) {
  const gridTheme = useGridTheme();
  const [filter, setFilter] = useState(noFilter);
  const [limit, setLimit] = useState(pageSize);
  const [items, setItems] = useState<Item[]>([]);
  const [total, setTotal] = useState(0);
  const [error, setError] = useState('');
  const [selected, setSelected] = useState<Item>();
  const [clearing, setClearing] = useState(false); // asks to confirm
  const [clears, setClears] = useState(0);

  useEffect(() => {
    let old = false; // an answer to a filter changed since
    const t = window.setTimeout(() => {
      History(profileId, api.HistoryFilter.createFrom(filter), limit).then(
        (page) => {
          if (old) return;
          setItems(page.items);
          setTotal(page.total);
          setError('');
        },
        (e: unknown) => {
          if (!old) setError(errorText(e));
        },
      );
    }, 150);
    return () => {
      old = true;
      window.clearTimeout(t);
    };
  }, [profileId, filter, limit, revision, clears]);

  const change = (patch: Partial<typeof noFilter>) => {
    setFilter({ ...filter, ...patch });
    setLimit(pageSize);
  };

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

  const columns = useMemo<ColDef<Item>[]>(
    () => [
      {
        headerName: 'Оператор',
        valueGetter: (p) => (p.data ? firstLine(p.data.entry.sql) : ''),
        flex: 1,
        minWidth: 240,
      },
      {
        headerName: 'Время',
        valueGetter: (p) => (p.data ? new Date(p.data.entry.time as string) : undefined),
        valueFormatter: (p) => (p.value instanceof Date ? p.value.toLocaleString() : ''),
        width: 150,
      },
      {
        headerName: 'Подключение',
        hide: !filter.all,
        valueGetter: (p) => (p.data ? p.data.profile || 'удалено' : ''),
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
    [filter.all],
  );

  const rowClassRules = useMemo<RowClassRules<Item>>(
    () => ({
      'row-failed': (p) => !!p.data?.entry.error,
      'row-natural': (p) => (p.data?.entry.stats?.seqReads ?? 0) > 0,
    }),
    [],
  );

  return (
    <div className="history-view">
      <div className="history-filter">
        <input
          placeholder="Фильтр по тексту"
          value={filter.text}
          onChange={(e) => {
            change({ text: e.target.value });
          }}
        />
        <label>
          с{' '}
          <input
            type="date"
            aria-label="С даты"
            value={filter.from}
            onChange={(e) => {
              change({ from: e.target.value });
            }}
          />
        </label>
        <label>
          по{' '}
          <input
            type="date"
            aria-label="По дату"
            value={filter.to}
            onChange={(e) => {
              change({ to: e.target.value });
            }}
          />
        </label>
        <label title="Искать в истории всех подключений, в том числе удалённых">
          <input
            type="checkbox"
            checked={filter.all}
            onChange={(e) => {
              change({ all: e.target.checked });
            }}
          />{' '}
          Все подключения
        </label>
        <label title="Одинаковые запросы показать один раз, с последним запуском">
          <input
            type="checkbox"
            checked={filter.unique}
            onChange={(e) => {
              change({ unique: e.target.checked });
            }}
          />{' '}
          Без повторов
        </label>
        {error && <span className="status-error">{error}</span>}
        <span className="grow" />
        <span className="muted">
          {items.length < total
            ? `${rowsText(items.length)} из ${rowsText(total)}`
            : `Найдено: ${rowsText(total)}`}
        </span>
        {items.length < total && (
          <button
            type="button"
            onClick={() => {
              setLimit(limit + pageSize);
            }}
          >
            Показать ещё
          </button>
        )}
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
        <AgGridReact<Item>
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
            if (e.data) onPick(e.data.entry.sql);
          }}
        />
      </div>
      {selected && (
        <div className="history-detail">
          <div className="flat history-actions">
            <button
              type="button"
              onClick={() => {
                onPick(selected.entry.sql);
              }}
            >
              В редактор
            </button>
            <button
              type="button"
              title="План в текущей транзакции вкладки"
              onClick={() => {
                onPlan(selected.entry.sql);
              }}
            >
              План
            </button>
            {selected.entry.error && <span className="status-error">{selected.entry.error}</span>}
          </div>
          <pre>{selected.entry.sql}</pre>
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
            Все запросы этого подключения будут удалены из истории, не только найденные фильтром. В
            резервных копиях они останутся.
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
