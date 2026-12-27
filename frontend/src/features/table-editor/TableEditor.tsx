import { LoadError } from '../../shared/LoadError';
import { Tabs } from '../../shared/Tabs';
import { EmptyState } from '../../shared/EmptyState';
import { useEffect, useMemo, useState } from 'react';

import { ContextMenu } from '../../shared/ContextMenu';
import { menuAt, type MenuPlace } from '../../shared/menuAt';
import { Icon } from '../../shared/Icon';
import { DdlView } from '../object-editor/DdlView';
import { GrantsView } from '../object-editor/GrantsView';
import { DepsView } from '../object-editor/DepsView';
import { useRelationDetails } from '../object-editor/useRelationDetails';
import { ApplyDialog } from './ApplyDialog';
import { ColumnsTab } from './ColumnsTab';
import { ConstraintsTab } from './ConstraintsTab';
import { DataTab } from './DataTab';
import { IndicesTab } from './IndicesTab';
import { TriggersTab } from './TriggersTab';
import { tableMenu } from './tableMenu';
import { type TableEvents, useTableEditor } from './useTableEditor';

type Tab = 'columns' | 'constraints' | 'indices' | 'triggers' | 'data' | 'deps' | 'grants' | 'ddl';

const tabTitles: Record<Tab, string> = {
  columns: 'Поля',
  constraints: 'Ограничения',
  indices: 'Индексы',
  triggers: 'Триггеры',
  data: 'Данные',
  deps: 'Зависимости',
  grants: 'Права',
  ddl: 'DDL',
};

interface TableEditorProps {
  connId: string;
  docId: string;
  name: string; // '' for a new table
  prod: boolean;
  onOpenObject: (kind: string, name: string) => void;
  onImport: (table: string) => void;
  onRenamed: (name: string) => void;
  onDropped: () => void;
  onDirty: (dirty: boolean) => void;
}

// TableEditor edits a table, or creates one: changes pile up here and
// «Применить» shows the ALTER script before it runs.
export function TableEditor(props: TableEditorProps) {
  const { connId, docId, name, prod, onOpenObject, onImport, onRenamed, onDropped, onDirty } =
    props;
  const [tab, setTab] = useState<Tab>('columns');
  const [menu, setMenu] = useState<MenuPlace>();
  const [dataOpened, setDataOpened] = useState(false);
  const [dataDirty, setDataDirty] = useState(false);
  const events = useMemo<TableEvents>(() => ({ onRenamed, onDropped }), [onRenamed, onDropped]);
  const e = useTableEditor(connId, docId, name, events);
  const { info, base, table } = e;
  // Read again with the server version and on a tab change: triggers are
  // edited in documents of their own.
  const revision = useMemo(() => ({ base, tab }), [base, tab]);
  const { details, error, retry } = useRelationDetails(connId, 'table', base?.name ?? '', revision);

  useEffect(() => {
    onDirty(e.dirty || dataDirty);
  }, [e.dirty, dataDirty, onDirty]);

  if (e.loadError) return <LoadError error={e.loadError} onRetry={e.retry} />;
  if (!info || !table) return <EmptyState />;

  const isNew = base === null;
  const tabs: Tab[] = isNew
    ? ['columns', 'constraints', 'indices']
    : ['columns', 'constraints', 'indices', 'triggers', 'data', 'deps', 'grants', 'ddl'];

  return (
    <div className="table-editor">
      <div className="toolbar routine-toolbar te-head">
        {info.readOnly ? (
          <span className="muted">Только просмотр</span>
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
        {!isNew && !info.readOnly && (
          <>
            <button
              type="button"
              title="Триггеры, индексы, очистка и удаление таблицы"
              aria-haspopup="menu"
              onClick={(ev) => {
                setMenu(menuAt(ev.currentTarget));
              }}
            >
              Таблица
              <Icon name="down" size={14} />
            </button>
            <button
              type="button"
              title="Загрузить в таблицу строки из файла или буфера обмена"
              onClick={() => {
                onImport(base.name);
              }}
            >
              <Icon name="download" />
              Импорт…
            </button>
          </>
        )}
        {isNew && (
          <>
            <input
              className="te-name"
              placeholder="Имя таблицы"
              value={table.name}
              onChange={(ev) => {
                e.setTable({ ...table, name: ev.target.value.toUpperCase() });
              }}
            />
            <select
              value={table.temporary}
              onChange={(ev) => {
                e.setTable({ ...table, temporary: ev.target.value });
              }}
            >
              <option value="">Обычная</option>
              <option value="PRESERVE">GTT, ON COMMIT PRESERVE ROWS</option>
              <option value="DELETE">GTT, ON COMMIT DELETE ROWS</option>
            </select>
          </>
        )}
        <Tabs
          label="Разделы таблицы"
          items={tabs.map((t) => ({ id: t, label: tabTitles[t] }))}
          active={tab}
          onChange={(t) => {
            setTab(t);
            if (t === 'data') setDataOpened(true);
          }}
        />
        {!isNew && table.temporary && (
          <span className="muted">GTT ON COMMIT {table.temporary} ROWS</span>
        )}
        <input
          className="grow te-description"
          placeholder="Описание таблицы"
          title={table.description || 'Описание таблицы'}
          value={table.description}
          onChange={(ev) => {
            e.setTable({ ...table, description: ev.target.value });
          }}
        />
        {e.status && (
          <span className={e.status.ok ? 'status-ok' : 'status-error'} title={e.status.text}>
            {e.status.text}
          </span>
        )}
      </div>
      {e.halfway && (
        <div className="warn-banner" role="alert">
          {e.halfway.restore
            ? `Изменение остановилось на полпути. Сняты и не созданы заново: ${e.halfway.restore.lost.join(', ')}.`
            : 'Изменение остановилось на полпути. Не удалось узнать, все ли ограничения и индексы на месте.'}{' '}
          <button type="button" disabled={e.busy} onClick={e.planRestore}>
            {e.halfway.restore ? 'Вернуть…' : 'Проверить'}
          </button>
        </div>
      )}
      {menu && (
        <ContextMenu
          {...menu}
          items={tableMenu({
            name: table.name,
            busy: e.busy,
            edited: e.dirty || dataDirty,
            onAction: e.planAction,
            onDrop: e.planDrop,
          })}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
      <div className="te-body">
        {tab === 'columns' && (
          <ColumnsTab
            connId={connId}
            docId={docId}
            info={info}
            base={base}
            table={table}
            setTable={e.setTable}
            onOpenObject={onOpenObject}
          />
        )}
        {error && <LoadError error={error} onRetry={retry} />}
        {tab === 'constraints' && (
          <ConstraintsTab info={info} table={table} details={details} onChange={e.setTable} />
        )}
        {tab === 'indices' && (
          <IndicesTab info={info} table={table} details={details} onChange={e.setTable} />
        )}
        {tab === 'triggers' && details && (
          <TriggersTab connId={connId} list={details.triggers} onOpen={onOpenObject} />
        )}
        {dataOpened && base && (
          <div className="te-data-host" hidden={tab !== 'data'}>
            <DataTab
              connId={connId}
              docId={docId}
              table={base.name}
              prod={prod}
              active={tab === 'data' && !e.running}
              onDirty={setDataDirty}
            />
          </div>
        )}
        {tab === 'grants' && base && <GrantsView connId={connId} kind="table" name={base.name} />}
        {tab === 'deps' && base && (
          <DepsView
            connId={connId}
            kind="table"
            name={base.name}
            revision={JSON.stringify(base)}
            onOpen={onOpenObject}
          />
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
