import { describe, expect, test } from 'vitest';

import { exported, exporting } from './exportText';

const done = { path: 'C:/r.xlsx', rows: 5, shortened: 0, canceled: false, error: '' };

describe('exported', () => {
  test.each([
    ['saved', {}, 'Сохранено строк: 5 → C:/r.xlsx'],
    ['no file chosen', { path: '', rows: 0, canceled: true }, ''],
    ['stopped', { path: '', canceled: true }, 'Экспорт прерван, файл не записан'],
    ['failed', { path: '', error: 'x' }, 'Экспорт не выполнен: x'],
  ])('%s', (_, r, want) => {
    expect(exported({ ...done, ...r })).toBe(want);
  });

  test('says first that texts were cut', () => {
    expect(exported({ ...done, shortened: 2 })).toMatch(/^Обрезано значений: 2.*32 767.*r\.xlsx$/);
  });
});

test('exporting counts the rows', () => {
  expect(exporting(0)).toBe('Экспорт…');
  expect(exporting(1500)).toMatch(/строк: 1\s500$/);
});
