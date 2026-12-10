import { useEffect, useMemo, useState } from 'react';

import { DdlView } from '../object-editor/DdlView';
import { ApplyDialog } from './ApplyDialog';
import { ChecksTab } from './ChecksTab';
import { ColumnsTab } from './ColumnsTab';
import { DataTab } from './DataTab';
import { IndicesTab } from './IndicesTab';
import { KeysTab } from './KeysTab';
import { TriggersTab } from './TriggersTab';
import { type TableEvents, useTableEditor } from './useTableEditor';

type Tab = 'columns' | 'keys' | 'indices' | 'checks' | 'triggers' | 'data' | 'ddl';

const tabTitles: Record<Tab, string> = {
  columns: 'Поля',
  keys: 'Ключи',
  indices: 'Индексы',
  checks: 'CHECK',
  triggers: 'Триггеры',
  data: 'Данные',
  ddl: 'DDL',
};

interface TableEditorProps {
  connId: string;
  docId: string;
  name: string; // '' for a new table
  prod: boolean;
  onOpenObject: (kind: string, name: string) => void;
  onRenamed: (name: string) => void;
  onDropped: () => void;
  onDirty: (dirty: boolean) => void;
}

// TableEditor edits a table, or creates one: changes pile up here and
// «Применить» shows the ALTER script before it runs.
export function TableEditor(props: TableEditorProps) {
  const { connId, docId, name, prod, onOpenObject, onRenamed, onDropped, onDirty } = props;
  const [tab, setTab] = useState<Tab>('columns');
  const [dataOpened, setDataOpened] = useState(false);
  const [dataDirty, setDataDirty] = useState(false);
  const events = useMemo<TableEvents>(() => ({ onRenamed, onDropped }), [onRenamed, onDropped]);
  const e = useTableEditor(connId, name, events);
  const { info, base, table } = e;

  useEffect(() => {
    onDirty(e.dirty || dataDirty);
  }, [e.dirty, dataDirty, onDirty]);

  if (e.loadError) return <div className="tree-error">{e.loadError}</div>;
  if (!info || !table) return <div className="empty muted">загрузка…</div>;

  const isNew = base === null;
  const tabs: Tab[] = isNew
    ? ['columns', 'keys', 'indices', 'checks']
    : ['columns', 'keys', 'indices', 'checks', 'triggers', 'data', 'ddl'];

  return (
    <div className="table-editor">
      <div className="routine-toolbar">
        {info.readOnly ? (
          <span className="muted">только просмотр</span>
        ) : (
          <button
            type="button"
            className="primary"
            disabled={e.busy || (!e.dirty && !isNew)}
            onClick={e.plan}
          >
            {isNew ? 'Создать' : 'Применить'}
          </button>
        )}
        <button type="button" disabled={!e.dirty || e.busy} onClick={e.revert}>
          Отменить правки
        </button>
        {isNew ? (
          <input
            className="te-name"
            value={table.name}
            onChange={(ev) => {
              e.setTable({ ...table, name: ev.target.value.toUpperCase() });
            }}
          />
        ) : (
          <strong>{table.name}</strong>
        )}
        {isNew && (
          <select
            value={table.temporary}
            onChange={(ev) => {
              e.setTable({ ...table, temporary: ev.target.value });
            }}
          >
            <option value="">обычная</option>
            <option value="PRESERVE">GTT, ON COMMIT PRESERVE ROWS</option>
            <option value="DELETE">GTT, ON COMMIT DELETE ROWS</option>
          </select>
        )}
        {!isNew && table.temporary && (
          <span className="muted">GTT ON COMMIT {table.temporary} ROWS</span>
        )}
        <input
          className="grow"
          placeholder="описание"
          value={table.description}
          onChange={(ev) => {
            e.setTable({ ...table, description: ev.target.value });
          }}
        />
        {e.dirty && <span className="muted">изменена</span>}
        {e.status && (
          <span className={e.status.ok ? 'status-ok' : 'status-error'} title={e.status.text}>
            {e.status.text}
          </span>
        )}
        {!isNew && !info.readOnly && (
          <button type="button" className="danger" disabled={e.busy} onClick={e.planDrop}>
            Удалить таблицу
          </button>
        )}
      </div>
      <div className="sub-tabs">
        {tabs.map((t) => (
          <button
            key={t}
            type="button"
            className={t === tab ? 'active' : ''}
            onClick={() => {
              setTab(t);
              if (t === 'data') setDataOpened(true);
            }}
          >
            {tabTitles[t]}
          </button>
        ))}
      </div>
      <div className="te-body">
        {tab === 'columns' && (
          <ColumnsTab info={info} base={base} table={table} onChange={e.setTable} />
        )}
        {tab === 'keys' && <KeysTab info={info} table={table} onChange={e.setTable} />}
        {tab === 'indices' && <IndicesTab info={info} table={table} onChange={e.setTable} />}
        {tab === 'checks' && <ChecksTab table={table} onChange={e.setTable} />}
        {tab === 'triggers' && base && (
          <TriggersTab connId={connId} table={base.name} revision={base} onOpen={onOpenObject} />
        )}
        {dataOpened && base && (
          <div className="te-data-host" hidden={tab !== 'data'}>
            <DataTab
              connId={connId}
              docId={docId}
              table={base.name}
              prod={prod}
              onDirty={setDataDirty}
            />
          </div>
        )}
        {tab === 'ddl' && base && (
          <DdlView key={JSON.stringify(base)} connId={connId} kind="table" name={base.name} />
        )}
      </div>
      {e.review && (
        <ApplyDialog
          review={e.review}
          prod={prod}
          onApply={e.apply}
          onTakeServer={e.takeServer}
          onCancel={e.cancelReview}
        />
      )}
    </div>
  );
}
