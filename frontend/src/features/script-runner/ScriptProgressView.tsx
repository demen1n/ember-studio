import type { ReactNode } from 'react';

import { Icon } from '../../shared/Icon';
import type { api } from '../../wailsjs/go/models';
import type { ItemStatus, ScriptDone, ScriptEvent } from './events';

interface ScriptProgressViewProps {
  plan?: api.ScriptPlan;
  events: (ScriptEvent | undefined)[];
  running: boolean;
  done?: ScriptDone;
  error: string;
  onCancel: () => void;
  onSelect: (start: number, end: number) => void;
}

const statusText: Record<ItemStatus, string> = {
  pending: 'ожидает',
  ok: 'ок',
  error: 'ошибка',
  skipped: 'пропущен',
  'rolled-back': 'откачен',
  unknown: 'неизвестно, сохранён ли',
};

const statusIcon: Record<ItemStatus, ReactNode> = {
  pending: '·',
  ok: <Icon name="commit" size={14} />,
  error: <Icon name="close" size={14} />,
  skipped: '–',
  'rolled-back': <Icon name="rollback" size={14} />,
  unknown: '?',
};

function doneText(d: ScriptDone): string {
  const parts = [`ок ${String(d.ok)}`];
  if (d.failed) parts.push(`ошибок ${String(d.failed)}`);
  if (d.rolledBack) parts.push(`откачено ${String(d.rolledBack)}`);
  if (d.unknown) parts.push(`неизвестно, сохранено ли, ${String(d.unknown)}`);
  if (d.skipped) parts.push(`пропущено ${String(d.skipped)}`);
  const head = d.canceled
    ? 'Отменено'
    : d.failed || d.unknown || d.error
      ? 'Завершено с ошибками'
      : 'Выполнено';
  return `${head}: ${parts.join(', ')} · ${(d.elapsedMs / 1000).toFixed(2)} с`;
}

// ScriptProgressView lists the statements of a script run with their state.
// A click selects the statement in the editor.
export function ScriptProgressView(props: ScriptProgressViewProps) {
  const { plan, events, running, done, error, onCancel, onSelect } = props;
  const finished = events.filter((e) => e && e.status !== 'pending').length;

  return (
    <div className="script-progress">
      <div className="script-progress-head">
        {running && (
          <>
            <span>
              Выполняется: {finished} из {plan?.items.length ?? '…'}
            </span>
            <button type="button" onClick={onCancel}>
              Отменить
            </button>
          </>
        )}
        {!running && done && (
          <span
            className={
              done.failed || done.unknown || done.canceled || done.error
                ? 'status-error'
                : 'status-ok'
            }
          >
            {doneText(done)}
          </span>
        )}
        {done?.error && <span className="status-error">{done.error}</span>}
        {error && <span className="status-error">{error}</span>}
        {!plan && !running && !error && (
          <span className="muted">F9 — выполнить весь текст как скрипт</span>
        )}
      </div>
      {plan && (
        <div className="script-items">
          {plan.items.map((it, i) => {
            const e = events[i];
            const st: ItemStatus = e?.status ?? 'pending';
            const message = e?.error?.message ?? e?.note ?? it.note;
            return (
              <div
                key={it.start}
                className={`script-item st-${st}`}
                onClick={() => {
                  onSelect(it.start, it.end);
                }}
              >
                <span className="num">{i + 1}</span>
                <span className="st" title={statusText[st]}>
                  {statusIcon[st]}
                </span>
                <span className="time">
                  {e && e.elapsedMs > 0 ? `${e.elapsedMs.toFixed(1)} мс` : ''}
                </span>
                <span className="sql">{it.preview}</span>
                {message && (
                  <span className="note" title={message}>
                    {message}
                  </span>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
