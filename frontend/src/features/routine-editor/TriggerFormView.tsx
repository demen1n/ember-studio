import { useEffect, useState } from 'react';

import { Explorer } from '../../wailsjs/go/api/App';
import type { meta } from '../../wailsjs/go/models';
import {
  dbEvents,
  ddlEvents,
  dmlEvents,
  formWith,
  toggleEvent,
  triggerKinds,
  typeWith,
  withKind,
} from './trigger';

interface TriggerFormViewProps {
  connId: string;
  form: meta.TriggerForm;
  isNew: boolean; // the name may change only before the first compile
  readOnly: boolean;
  onChange: (f: meta.TriggerForm) => void;
}

// TriggerFormView edits the trigger header: what it fires on, when, its
// position and state.
export function TriggerFormView({ connId, form, isNew, readOnly, onChange }: TriggerFormViewProps) {
  const [tables, setTables] = useState<string[]>([]);
  useEffect(() => {
    Explorer(connId).then(
      (x) => {
        setTables(
          x.groups
            .filter((g) => g.kind === 'table' || g.kind === 'view')
            .flatMap((g) => g.items.filter((i) => !i.system).map((i) => i.name)),
        );
      },
      () => undefined,
    );
  }, [connId]);

  const t = form.type;
  const events = t.events;
  const set = (patch: Partial<meta.TriggerForm>) => {
    onChange(formWith(form, patch));
  };
  const setType = (patch: Partial<meta.TriggerType>) => {
    set({ type: typeWith(t, patch) });
  };

  return (
    <fieldset className="trigger-form" disabled={readOnly}>
      <label>
        Имя
        <input
          value={form.name}
          disabled={!isNew}
          onChange={(e) => {
            set({ name: e.target.value });
          }}
        />
      </label>
      <label>
        Срабатывает на
        <select
          value={t.kind}
          onChange={(e) => {
            onChange(withKind(form, Number(e.target.value)));
          }}
        >
          {triggerKinds.map((k) => (
            <option key={k.value} value={k.value}>
              {k.label}
            </option>
          ))}
        </select>
      </label>
      {t.kind === 0 && (
        <label>
          Таблица
          <select
            value={form.table}
            onChange={(e) => {
              set({ table: e.target.value });
            }}
          >
            <option value="">—</option>
            {tables.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </label>
      )}
      {t.kind !== 1 && (
        <label>
          Фаза
          <select
            value={t.phase}
            onChange={(e) => {
              setType({ phase: e.target.value });
            }}
          >
            <option value="BEFORE">BEFORE</option>
            <option value="AFTER">AFTER</option>
          </select>
        </label>
      )}
      {t.kind === 0 && (
        <span className="trigger-events">
          {dmlEvents.map((ev) => (
            <label key={ev} className="check">
              <input
                type="checkbox"
                checked={events.includes(ev)}
                onChange={() => {
                  setType({ events: toggleEvent(events, ev) });
                }}
              />
              {ev}
            </label>
          ))}
        </span>
      )}
      {t.kind === 1 && (
        <label>
          Событие
          <select
            value={events[0] ?? ''}
            onChange={(e) => {
              setType({ events: [e.target.value] });
            }}
          >
            {dbEvents.map((ev) => (
              <option key={ev} value={ev}>
                ON {ev}
              </option>
            ))}
          </select>
        </label>
      )}
      {t.kind === 2 && (
        <>
          <label className="check">
            <input
              type="checkbox"
              checked={t.any}
              onChange={(e) => {
                setType({ any: e.target.checked, events: [] });
              }}
            />
            ANY DDL STATEMENT
          </label>
          {!t.any && (
            <select
              multiple
              className="ddl-events"
              value={events}
              onChange={(e) => {
                setType({ events: Array.from(e.target.selectedOptions, (o) => o.value) });
              }}
            >
              {ddlEvents.map((ev) => (
                <option key={ev} value={ev}>
                  {ev}
                </option>
              ))}
            </select>
          )}
        </>
      )}
      <label>
        Позиция
        <input
          type="number"
          min={0}
          max={32767}
          className="narrow"
          value={form.position}
          onChange={(e) => {
            set({ position: Number(e.target.value) || 0 });
          }}
        />
      </label>
      <label title="С чьими правами работает триггер: владельца или того, кто меняет данные. Firebird 4 и новее">
        SQL SECURITY
        <select
          value={form.security}
          onChange={(e) => {
            set({ security: e.target.value });
          }}
        >
          <option value="">По умолчанию</option>
          <option value="DEFINER">DEFINER</option>
          <option value="INVOKER">INVOKER</option>
        </select>
      </label>
      <label className="check">
        <input
          type="checkbox"
          checked={form.active}
          onChange={(e) => {
            set({ active: e.target.checked });
          }}
        />
        Активен
      </label>
    </fieldset>
  );
}
