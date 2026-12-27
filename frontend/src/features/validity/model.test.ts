import { expect, test } from 'vitest';

import { api, meta } from '../../wailsjs/go/models';
import { merged, rowsOf, shown, summary, type Tried } from './model';

const compiled = (name: string, o: Partial<meta.Compiled> = {}) =>
  new meta.Compiled({ kind: 'procedure', name, invalid: false, noBody: false, ...o });
const outcome = (name: string, error = '', skipped = false) =>
  new api.CompileOutcome({ kind: 'procedure', name, error, skipped });

test.each<[Partial<meta.Compiled>, Tried | undefined, boolean, string]>([
  [{}, undefined, false, ''],
  [{ invalid: true }, undefined, true, 'Отмечен сервером как недействительный'],
  [{ noBody: true }, undefined, true, 'У пакета нет тела'],
  [{}, { error: '', skipped: false, check: true }, false, 'Компилируется'],
  [
    { invalid: true },
    { error: '', skipped: false, check: true },
    true,
    'Отмечен сервером, но компилируется',
  ],
  [{ invalid: true }, { error: '', skipped: false, check: false }, false, 'Перекомпилирован'],
  [{}, { error: 'mismatch', skipped: false, check: true }, true, 'mismatch'],
  [{}, { error: 'нет текста', skipped: true, check: true }, true, 'Не проверен: нет текста'],
])('row %#', (marks, tried, bad, note) => {
  const map = new Map(tried ? [['procedure P', tried]] : []);
  expect(rowsOf([compiled('P', marks)], map)[0]).toMatchObject({ bad, note });
});

test('shown keeps what was just compiled', () => {
  const rows = rowsOf([compiled('A', { invalid: true }), compiled('B'), compiled('AB')], new Map());
  const names = (...args: [boolean, string, string[]]) =>
    shown(rows, args[0], args[1], new Set(args[2])).map((r) => r.name);
  expect(names(true, '', [])).toEqual(['A']);
  expect(names(true, '', ['procedure B'])).toEqual(['A', 'B']);
  expect(names(false, ' b', [])).toEqual(['B', 'AB']);
});

test('merged keeps earlier outcomes', () => {
  const first = merged(new Map(), [outcome('A', 'x'), outcome('B')], true);
  const second = merged(first, [outcome('A')], false);
  expect(second.get('procedure A')).toEqual({ error: '', skipped: false, check: false });
  expect(second.get('procedure B')).toEqual({ error: '', skipped: false, check: true });
});

test('summary', () => {
  const rep = (stopped = '') =>
    new api.CompileReport({
      outcomes: [outcome('A'), outcome('B', 'x'), outcome('C', 'y', true)],
      stopped,
    });
  expect(summary(rep(), true)).toBe('Проверено: 2, не компилируются: 1, пропущено: 1');
  expect(summary(rep('остановлено'), false)).toBe(
    'Перекомпилировано: 1, с ошибкой: 1, пропущено: 1, остановлено',
  );
});
