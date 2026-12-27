import { PlanGrant, PlanObject, PlanRevoke } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import type { Action } from './context';

export function setGenerator(connId: string, name: string, value: string): Action {
  return {
    question: `Установить значение генератора ${name}?`,
    run: 'Установить',
    plan: () => PlanObject(connId, 'generator', name, 'value', value),
  };
}

export function setMessage(connId: string, name: string, message: string): Action {
  return {
    question: `Изменить текст исключения ${name}?`,
    run: 'Изменить',
    plan: () => PlanObject(connId, 'exception', name, 'message', message),
  };
}

const switched: Record<string, string> = { trigger: 'триггер', index: 'индекс' };

// switchObject turns a trigger or an index on or off.
export function switchObject(connId: string, kind: string, name: string, on: boolean): Action {
  const verb = on ? 'Включить' : 'Отключить';
  return {
    question: `${verb} ${switched[kind] ?? kind} ${name}?`,
    run: verb,
    plan: () => PlanObject(connId, kind, name, on ? 'on' : 'off', ''),
  };
}

// computeStatistics is for an index, for those of a table or, without a
// name, for all of the database.
export function computeStatistics(connId: string, kind: 'index' | 'table', name: string): Action {
  const what = name === '' ? 'всех индексов базы' : kind === 'table' ? `индексов ${name}` : name;
  return {
    question: `Пересчитать статистику ${what}?`,
    run: 'Пересчитать',
    empty: 'Активных индексов нет.',
    plan: () => PlanObject(connId, kind, name, 'statistics', ''),
  };
}

export function grant(connId: string, kind: string, name: string, to: api.GrantInput): Action {
  return {
    question: `Выдать права на ${name}?`,
    run: 'Выдать',
    plan: () => PlanGrant(connId, kind, name, to),
  };
}

export function revoke(connId: string, kind: string, name: string, row: api.GrantRow): Action {
  return {
    question: `Отозвать права на ${name}?`,
    run: 'Отозвать',
    empty: 'Этих прав уже нет.',
    plan: () => PlanRevoke(connId, kind, name, row.kind, row.grantee, row.option),
  };
}
