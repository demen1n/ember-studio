import { meta } from '../../wailsjs/go/models';

export const triggerKinds = [
  { value: 0, label: 'Таблица / представление' },
  { value: 1, label: 'База данных' },
  { value: 2, label: 'DDL' },
];

export const dmlEvents = ['INSERT', 'UPDATE', 'DELETE'];

export const dbEvents = [
  'CONNECT',
  'DISCONNECT',
  'TRANSACTION START',
  'TRANSACTION COMMIT',
  'TRANSACTION ROLLBACK',
];

export const ddlEvents = [
  'CREATE TABLE', 'ALTER TABLE', 'DROP TABLE',
  'CREATE PROCEDURE', 'ALTER PROCEDURE', 'DROP PROCEDURE',
  'CREATE FUNCTION', 'ALTER FUNCTION', 'DROP FUNCTION',
  'CREATE TRIGGER', 'ALTER TRIGGER', 'DROP TRIGGER',
  'CREATE EXCEPTION', 'ALTER EXCEPTION', 'DROP EXCEPTION',
  'CREATE VIEW', 'ALTER VIEW', 'DROP VIEW',
  'CREATE DOMAIN', 'ALTER DOMAIN', 'DROP DOMAIN',
  'CREATE ROLE', 'ALTER ROLE', 'DROP ROLE',
  'CREATE INDEX', 'ALTER INDEX', 'DROP INDEX',
  'CREATE SEQUENCE', 'ALTER SEQUENCE', 'DROP SEQUENCE',
  'CREATE USER', 'ALTER USER', 'DROP USER',
  'CREATE COLLATION', 'DROP COLLATION', 'ALTER CHARACTER SET',
  'CREATE PACKAGE', 'ALTER PACKAGE', 'DROP PACKAGE',
  'CREATE PACKAGE BODY', 'DROP PACKAGE BODY',
  'CREATE MAPPING', 'ALTER MAPPING', 'DROP MAPPING',
]; // prettier-ignore

// formWith returns a copy of a trigger form with some fields changed.
export function formWith(f: meta.TriggerForm, patch: Partial<meta.TriggerForm>): meta.TriggerForm {
  return meta.TriggerForm.createFrom({
    name: f.name,
    table: f.table,
    active: f.active,
    type: f.type,
    position: f.position,
    security: f.security,
    ...patch,
  });
}

// typeWith returns a copy of a trigger type with some fields changed.
export function typeWith(t: meta.TriggerType, patch: Partial<meta.TriggerType>): meta.TriggerType {
  return meta.TriggerType.createFrom({
    kind: t.kind,
    phase: t.phase,
    events: t.events,
    any: t.any,
    ...patch,
  });
}

// withKind switches the trigger kind, keeping what still makes sense.
export function withKind(f: meta.TriggerForm, kind: number): meta.TriggerForm {
  const type =
    kind === 0
      ? { kind, phase: f.type.phase || 'BEFORE', events: ['INSERT'], any: false }
      : kind === 1
        ? { kind, phase: '', events: ['CONNECT'], any: false }
        : { kind, phase: f.type.phase || 'AFTER', events: [], any: true };
  return formWith(f, { type: meta.TriggerType.createFrom(type) });
}

// toggleEvent adds or removes a table event, keeping the canonical order.
export function toggleEvent(events: string[], ev: string): string[] {
  const set = new Set(events);
  if (!set.delete(ev)) set.add(ev);
  return dmlEvents.filter((e) => set.has(e));
}

// summary describes a trigger header in one line, for the diff view.
export function summary(f: meta.TriggerForm): string {
  const t = f.type;
  const what =
    t.kind === 1
      ? `ON ${t.events.join(' OR ')}`
      : `${t.phase} ${t.any ? 'ANY DDL STATEMENT' : t.events.join(' OR ')}`;
  const table = t.kind === 0 ? ` FOR ${f.table}` : '';
  return `-- ${f.name}${table} ${f.active ? 'ACTIVE' : 'INACTIVE'} ${what} POSITION ${String(f.position)}${f.security ? ` SQL SECURITY ${f.security}` : ''}`;
}
