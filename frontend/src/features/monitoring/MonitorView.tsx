import { useState } from 'react';

import { useDateFormat } from '../../app/settings';
import { Splitter } from '../../shared/Splitter';
import { useStoredSize } from '../../shared/useStoredSize';
import { attachmentColumns, statementColumns, transactionColumns } from './columns';
import { showDate } from '../results/dates';
import { DatabaseInfo } from './DatabaseInfo';
import { stateActive } from './format';
import { MonitorGrid } from './MonitorGrid';
import { StatementDetail } from './StatementDetail';
import { StopDialog, type StopTarget } from './StopDialog';
import { useMonitor } from './useMonitor';
import { Icon } from '../../shared/Icon';

interface MonitorViewProps {
  connId: string;
  prod: boolean;
  readOnly: boolean;
  visible: boolean; // a hidden view does not refresh itself
}

type Tab = 'database' | 'attachments' | 'transactions' | 'statements';

const tabs: Tab[] = ['attachments', 'transactions', 'statements', 'database'];

const titles: Record<Tab, string> = {
  attachments: 'Подключения',
  transactions: 'Транзакции',
  statements: 'Запросы',
  database: 'База',
};

const intervals = [0, 5, 15, 60];

// MonitorView shows what happens in the database: connections, open
// transactions and statements, and stops them.
export function MonitorView({ connId, prod, readOnly, visible }: MonitorViewProps) {
  const dateFormat = useDateFormat();
  const [tab, setTab] = useState<Tab>('attachments');
  const [interval, setInterval] = useState(0);
  const [activeOnly, setActiveOnly] = useState(false);
  const [system, setSystem] = useState(false);
  const [only, setOnly] = useState<number>(); // objects of one connection
  const [selected, setSelected] = useState<number>(); // in the open list
  const [target, setTarget] = useState<StopTarget>();
  const [height, setHeight] = useStoredSize('monitor.detail', 180, 60, 900);
  const { snapshot, error, busy, refresh } = useMonitor(connId, visible, interval);

  const all = snapshot?.attachments ?? [];
  const hidden = new Set(system ? [] : all.filter((a) => a.system).map((a) => a.id));
  const shown = (attachmentId: number, state: number) =>
    !hidden.has(attachmentId) &&
    (only === undefined || only === attachmentId) &&
    (!activeOnly || state === stateActive);
  const attachments = all.filter((a) => shown(a.id, a.state));
  const transactions = snapshot?.transactions.filter((t) => shown(t.attachmentId, t.state)) ?? [];
  const statements = snapshot?.statements.filter((s) => shown(s.attachmentId, s.state)) ?? [];
  const counts: Partial<Record<Tab, number>> = {
    attachments: attachments.length,
    transactions: transactions.length,
    statements: statements.length,
  };

  const statement = statements.find((s) => s.id === selected);
  const transaction = transactions.find((t) => t.id === selected);
  const attachmentId =
    tab === 'attachments'
      ? selected
      : tab === 'transactions'
        ? transaction?.attachmentId
        : statement?.attachmentId;
  const attachment = all.find((a) => a.id === attachmentId);

  const disconnectHint = readOnly
    ? 'Профиль только для чтения'
    : attachment?.own
      ? 'Это подключение самой программы: отключите его кнопкой «Отключиться»'
      : 'Закрыть подключение, его транзакции откатятся';

  return (
    <div className="monitor-view">
      <div className="sub-tabs">
        {tabs.map((t) => (
          <button
            key={t}
            type="button"
            className={t === tab ? 'active' : ''}
            onClick={() => {
              setTab(t);
              setSelected(undefined);
            }}
          >
            {titles[t]}
            {snapshot && counts[t] !== undefined && <span className="muted"> ({counts[t]})</span>}
          </button>
        ))}
      </div>
      <div className="te-line">
        <button type="button" disabled={busy} onClick={() => void refresh()}>
          <Icon name="refresh" />
          Обновить
        </button>
        <label className="check">
          Обновлять
          <select
            value={interval}
            title="Снимок на нагруженном сервере стоит заметной работы; скрытая вкладка не обновляется"
            onChange={(e) => {
              setInterval(Number(e.target.value));
            }}
          >
            {intervals.map((n) => (
              <option key={n} value={n}>
                {n === 0 ? 'Вручную' : `Каждые ${String(n)} с`}
              </option>
            ))}
          </select>
        </label>
        {tab !== 'database' && (
          <>
            <label className="check">
              <input
                type="checkbox"
                checked={activeOnly}
                onChange={(e) => {
                  setActiveOnly(e.target.checked);
                }}
              />
              Только активные
            </label>
            <label className="check" title="Сборщик мусора и запись кэша сервера">
              <input
                type="checkbox"
                checked={system}
                onChange={(e) => {
                  setSystem(e.target.checked);
                }}
              />
              Служебные
            </label>
            {only === undefined ? (
              <button
                type="button"
                disabled={!attachment}
                title="Показать транзакции и запросы только этого подключения"
                onClick={() => {
                  setOnly(attachment?.id);
                }}
              >
                Только это подключение
              </button>
            ) : (
              <button
                type="button"
                onClick={() => {
                  setOnly(undefined);
                }}
              >
                Подключение {only}
                <Icon name="close" size={14} />
              </button>
            )}
            {tab === 'statements' && (
              <button
                type="button"
                className="danger"
                disabled={readOnly || statement?.state !== stateActive}
                title={readOnly ? 'Профиль только для чтения' : 'Прервать работающий запрос'}
                onClick={() => {
                  if (!statement) return;
                  const what = statement.sql.trim().slice(0, 200);
                  setTarget({ kind: 'statement', id: statement.id, what });
                }}
              >
                Прервать запрос…
              </button>
            )}
            <button
              type="button"
              className="danger"
              disabled={readOnly || !attachment || attachment.own || attachment.system}
              title={disconnectHint}
              onClick={() => {
                if (!attachment) return;
                const { id, user, address, process } = attachment;
                const what = [`Подключение ${String(id)}`, user, address, process]
                  .filter((x) => x !== '')
                  .join(' · ');
                setTarget({ kind: 'attachment', id, what });
              }}
            >
              Отключить…
            </button>
          </>
        )}
        <span className="grow" />
        {snapshot && (
          <span
            className="muted"
            title="Время сервера. Без прав администратора сервер показывает только подключения того же пользователя"
          >
            на {showDate(snapshot.taken, dateFormat)}
          </span>
        )}
      </div>
      {error && <div className="tree-error">{error}</div>}
      {!snapshot && !error && <div className="empty muted">Загрузка…</div>}
      {snapshot && tab === 'database' && <DatabaseInfo db={snapshot.database} />}
      {snapshot && tab !== 'database' && (
        <div className="monitor-grid">
          {tab === 'attachments' && (
            <MonitorGrid columns={attachmentColumns} rows={attachments} onSelect={setSelected} />
          )}
          {tab === 'transactions' && (
            <MonitorGrid columns={transactionColumns} rows={transactions} onSelect={setSelected} />
          )}
          {tab === 'statements' && (
            <MonitorGrid columns={statementColumns} rows={statements} onSelect={setSelected} />
          )}
        </div>
      )}
      {tab === 'statements' && statement && (
        <>
          <Splitter size={height} onResize={setHeight} after horizontal />
          <div className="monitor-detail" style={{ height, maxHeight: '70%' }}>
            <StatementDetail key={statement.id} connId={connId} statement={statement} />
          </div>
        </>
      )}
      {target && (
        <StopDialog
          connId={connId}
          prod={prod}
          target={target}
          onDone={() => {
            setTarget(undefined);
            void refresh();
          }}
          onCancel={() => {
            setTarget(undefined);
          }}
        />
      )}
    </div>
  );
}
