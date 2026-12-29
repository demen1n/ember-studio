import { describe, expect, test } from 'vitest';

import { importer } from '../../wailsjs/go/models';
import { buildJob, defaultOptions, type FieldMap, formatMs, mapHints, mapWarnings } from './model';

const field = (name: string, patch: Partial<importer.Field> = {}) =>
  importer.Field.createFrom({ name, notNull: false, generated: false, ...patch });
const map = (f: string, source: string, patch: Partial<FieldMap> = {}): FieldMap =>
  importer.FieldMap.createFrom({ field: f, source, generator: '', ...patch });

describe('mapWarnings', () => {
  test.each<[string, importer.Field[], FieldMap[], string[]]>([
    ['fine', [field('A', { notNull: true })], [map('A', 'column')], []],
    [
      'NOT NULL skipped',
      [field('A', { notNull: true }), field('B')],
      [map('A', 'skip'), map('B', 'column')],
      ['A: NOT NULL без значения и без умолчания'],
    ],
    [
      'NOT NULL without a mapping',
      [field('A', { notNull: true })],
      [map('B', 'column')],
      ['A: NOT NULL без значения и без умолчания'],
    ],
    [
      'the server fills it',
      [field('A', { notNull: true, generated: true })],
      [map('A', 'skip'), map('B', 'column')],
      [],
    ],
    [
      'a trigger may fill it',
      [field('A', { notNull: true, triggered: true })],
      [map('A', 'skip'), map('B', 'column')],
      [],
    ],
    ['no generator', [field('A')], [map('A', 'generator')], ['A: не выбран генератор']],
    ['generator', [field('A')], [map('A', 'generator', { generator: 'G' })], []],
    ['all skipped', [field('A')], [map('A', 'skip')], ['не выбрано ни одного поля']],
  ])('%s', (_, fields, maps, want) => {
    expect(mapWarnings(fields, maps)).toEqual(want);
  });
});

describe('mapHints', () => {
  const pos = field('POS', { notNull: true, triggered: true });
  const hint = ['POS: NOT NULL без значения, его должен подставить триггер BEFORE INSERT'];
  test.each<[string, importer.Field[], FieldMap[], string[]]>([
    ['skipped', [pos], [map('POS', 'skip')], hint],
    ['without a mapping', [pos], [], hint],
    ['mapped', [pos], [map('POS', 'column')], []],
    ['may be NULL', [field('A', { triggered: true })], [map('A', 'skip')], []],
    ['no trigger', [field('A', { notNull: true })], [map('A', 'skip')], []],
    [
      'a default',
      [field('A', { notNull: true, generated: true, triggered: true })],
      [map('A', 'skip')],
      [],
    ],
  ])('%s', (_, fields, maps, want) => {
    expect(mapHints(fields, maps)).toEqual(want);
  });
});

describe('buildJob', () => {
  test('match fields are for a merge only', () => {
    const o = { ...defaultOptions, match: ['ID'] };
    expect(buildJob('T', [], o, false).match).toEqual([]);
    expect(buildJob('T', [], { ...o, mode: 'merge' }, false).match).toEqual(['ID']);
  });

  test('dryRun is that of the run, not of the options', () => {
    const job = buildJob('T', [], { ...defaultOptions, dryRun: true }, false);
    expect(job.dryRun).toBe(false);
    expect(job.format).toMatchObject({ dateOrder: 'DMY', decimalComma: true });
  });
});

test.each([
  [0.4, '0 мс'],
  [999, '999 мс'],
  [1000, '1.0 с'],
  [61250, '61.3 с'],
])('formatMs %d', (ms, want) => {
  expect(formatMs(ms)).toBe(want);
});
