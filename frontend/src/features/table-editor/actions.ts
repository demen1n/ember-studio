import type { ddl } from '../../wailsjs/go/models';

// TableAction is an action of the table menu, as in internal/api.
export type TableAction = 'triggersOff' | 'triggersOn' | 'indicesOff' | 'indicesOn' | 'clear';

interface Titles {
  question: string;
  run: string; // the button
  done: string;
  empty: string; // when there is nothing to do
}

export const titles: Record<'alter' | 'drop' | 'restore' | TableAction, Titles> = {
  alter: {
    question: 'Применить изменения?',
    run: 'Применить',
    done: 'изменения применены',
    empty: 'Изменений нет.',
  },
  restore: {
    question: 'Вернуть снятые ограничения и индексы?',
    run: 'Вернуть',
    done: 'ограничения и индексы возвращены',
    empty: 'Всё на месте.',
  },
  drop: { question: 'Удалить таблицу?', run: 'Удалить', done: 'таблица удалена', empty: '' },
  triggersOff: {
    question: 'Отключить триггеры?',
    run: 'Отключить',
    done: 'триггеры отключены',
    empty: 'Активных триггеров нет.',
  },
  triggersOn: {
    question: 'Включить триггеры?',
    run: 'Включить',
    done: 'триггеры включены',
    empty: 'Отключённых триггеров нет.',
  },
  indicesOff: {
    question: 'Отключить индексы?',
    run: 'Отключить',
    done: 'индексы отключены',
    empty: 'Индексов, которые можно отключить, нет.',
  },
  indicesOn: {
    question: 'Включить индексы?',
    run: 'Включить',
    done: 'индексы включены',
    empty: 'Отключённых индексов нет.',
  },
  clear: {
    question: 'Очистить таблицу?',
    run: 'Очистить',
    done: 'таблица очищена',
    empty: '',
  },
};

// together tells the actions that run in one transaction where the server
// can: a failure leaves the table as it was.
export function together(action: keyof typeof titles): boolean {
  return action === 'alter' || action === 'restore';
}

// selectable tells the actions whose statements do not depend on each other:
// some of them may be left out.
export function selectable(action: keyof typeof titles): boolean {
  return action.startsWith('triggers') || action.startsWith('indices');
}

// scriptOf joins the statements that are not left out, as ddl.Plan.Script.
export function scriptOf(statements: ddl.Statement[], skipped: ReadonlySet<number>): string {
  return statements
    .filter((_, i) => !skipped.has(i))
    .map((s) => `${s.sql};\n`)
    .join('');
}
