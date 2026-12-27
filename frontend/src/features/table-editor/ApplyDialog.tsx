import { useState } from 'react';

import type { ddl } from '../../wailsjs/go/models';
import type { Review } from './useTableEditor';
import { Icon } from '../../shared/Icon';
import { scriptOf, selectable, titles, together } from './actions';

interface ApplyDialogProps {
  review: Review;
  prod: boolean;
  onApply: (script: string, steps: boolean) => void;
  onTakeServer: (server: ddl.Table) => void;
  onCancel: () => void;
}

// ApplyDialog shows the script of the table editor before it runs:
// statements that may lose data are marked and need a confirmation of
// their own; what the server cannot do keeps the script from running.
export function ApplyDialog({ review, prod, onApply, onTakeServer, onCancel }: ApplyDialogProps) {
  const { plan: tp, action } = review;
  const title = titles[action];
  const plan = tp.plan;
  const [accepted, setAccepted] = useState(false);
  const [skipped, setSkipped] = useState<ReadonlySet<number>>(() => new Set());
  const [wantSteps, setWantSteps] = useState(false);
  const canTogether = together(action);
  const steps = !canTogether || plan.steps || wantSteps;
  const choice = selectable(action);
  const toggle = (i: number) => {
    const next = new Set(skipped);
    if (!next.delete(i)) next.add(i);
    setSkipped(next);
  };
  const dangers = plan.statements.filter((s) => s.danger !== '');
  const blocked = plan.blocked.length > 0;
  const empty = plan.statements.length === 0;
  const script = choice ? scriptOf(plan.statements, skipped) : tp.script;
  const canApply = !tp.changed && !blocked && script !== '' && (dangers.length === 0 || accepted);

  return (
    <div className="modal-backdrop">
      <div className="modal modal-wide">
        <h2>{title.question}</h2>
        {tp.changed && (
          <div className="warn-banner">
            {tp.server
              ? 'Таблицу изменили на сервере после открытия. Скрипт был бы построен по устаревшей версии.'
              : 'Таблицу удалили на сервере после открытия.'}
          </div>
        )}
        {blocked && (
          <div className="te-blocked">
            <strong>Так изменить таблицу нельзя:</strong>
            <ul>
              {plan.blocked.map((b) => (
                <li key={b}>{b}</li>
              ))}
            </ul>
          </div>
        )}
        {plan.warnings.length > 0 && (
          <ul className="te-warnings">
            {plan.warnings.map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        )}
        {!tp.changed && empty && !blocked && <div className="muted">{title.empty}</div>}
        {!tp.changed && !empty && (
          <div className="te-script">
            {plan.statements.map((s, i) => (
              <div key={i} className={s.danger ? 'stmt danger' : 'stmt'}>
                {choice ? (
                  <label className="check">
                    <input
                      type="checkbox"
                      checked={!skipped.has(i)}
                      onChange={() => {
                        toggle(i);
                      }}
                    />
                    <pre>{s.sql};</pre>
                  </label>
                ) : (
                  <pre>{s.sql};</pre>
                )}
                {s.danger && (
                  <div className="why">
                    <Icon name="exception" size={14} /> {s.danger}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
        {!tp.changed && !blocked && (
          <div className="muted">
            {steps
              ? 'Операции выполняются по одной, каждая подтверждается сразу (AUTODDL). При ошибке выполненные до неё останутся.'
              : 'Все операции выполняются одной транзакцией: при ошибке таблица останется прежней.'}
            {action === 'alter' &&
              steps &&
              ' Если ограничения и индексы окажутся сняты и не созданы заново, их можно будет вернуть.'}
            {prod && <strong> Подключение PROD.</strong>}
          </div>
        )}
        {canTogether && plan.statements.length > 1 && !blocked && !tp.changed && (
          <label
            className="check"
            title={
              plan.steps
                ? 'Firebird не переименует столбец, пока удаление CHECK или вычисляемого выражения не подтверждено'
                : 'Для случая, когда сервер не выполняет эти операции вместе'
            }
          >
            <input
              type="checkbox"
              checked={steps}
              disabled={plan.steps}
              onChange={(e) => {
                setWantSteps(e.target.checked);
              }}
            />
            По одной операции
          </label>
        )}
        {dangers.length > 0 && !blocked && !tp.changed && (
          <label className="check te-accept">
            <input
              type="checkbox"
              checked={accepted}
              onChange={(e) => {
                setAccepted(e.target.checked);
              }}
            />
            Понимаю, что данные могут быть потеряны ({dangers.length})
          </label>
        )}
        <div className="actions">
          {tp.changed && tp.server && (
            <button
              type="button"
              onClick={() => {
                if (tp.server) onTakeServer(tp.server);
              }}
            >
              Взять версию с сервера (правки пропадут)
            </button>
          )}
          <span className="grow" />
          <button
            type="button"
            className={dangers.length > 0 ? 'danger' : 'primary'}
            disabled={!canApply}
            onClick={() => {
              onApply(script, steps);
            }}
          >
            {title.run}
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
