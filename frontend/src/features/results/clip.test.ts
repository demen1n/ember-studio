import { describe, expect, test } from 'vitest';

import { cellText, toClip } from './clip';

const ru = { dates: 'dmy', decimal: 'comma' } as const;

describe('cellText', () => {
  test.each([
    [null, 'VARYING', ''],
    [undefined, 'VARYING', ''],
    ['12.05', 'INT64', '12,05'],
    [1.5, 'DOUBLE', '1,5'],
    ['12.05', 'VARYING', '12.05'],
    ['2026-09-24', 'DATE', '24.09.2026'],
    ['2026-09-24 10:11:12.0000', 'TIMESTAMP', '24.09.2026 10:11:12'],
    ['2026-09-24 10:11:12.5000', 'TIMESTAMP', '24.09.2026 10:11:12.5000'],
    [
      '2026-09-24 10:11:12.0000 Europe/Moscow',
      'TIMESTAMP WITH TIMEZONE',
      '24.09.2026 10:11:12 Europe/Moscow',
    ],
    ['10:11:12.0000', 'TIME', '10:11:12'],
    [{ blob: 'text', size: 5000, preview: 'abc' }, 'BLOB', '[BLOB, байт: 5000]'],
  ])('%o of %s', (v, type, want) => {
    expect(cellText(v, type, ru)).toBe(want);
  });

  test('a point where it is chosen', () => {
    expect(cellText('12.05', 'INT64', { ...ru, decimal: 'point' })).toBe('12.05');
  });
});

describe('toClip', () => {
  const one = (v: unknown, type: string) =>
    toClip([{ name: 'A', type, index: 0 }], [[v]], { ...ru, header: false });

  test('takes the columns asked for, in their order', () => {
    const columns = [
      { name: 'C', type: 'VARYING', index: 2 },
      { name: 'A', type: 'LONG', index: 0 },
    ];
    const rows = [
      ['1', 'x', 'c1'],
      ['2', 'y', null],
    ];
    expect(toClip(columns, rows, { ...ru, header: true }).text).toBe('C\tA\r\nc1\t1\r\n\t2');
  });

  test.each([
    ['a\tb', '"a\tb"'],
    ['a\nb', '"a\nb"'],
    ['say "hi"', '"say ""hi"""'],
    ['plain', 'plain'],
  ])('quotes %j', (v, want) => {
    expect(one(v, 'VARYING').text).toBe(want);
  });

  test.each([
    ['00123', 'VARYING', true],
    ['=1+1', 'VARYING', true],
    ['12345678901234567890', 'INT128', true],
    ['123.45', 'INT64', false],
    ['2026-09-24', 'DATE', false],
  ])('%s of %s is text for a spreadsheet: %s', (v, type, want) => {
    expect(one(v, type).html.includes("mso-number-format:'\\@'")).toBe(want);
  });

  test('escapes HTML and keeps lines in one cell', () => {
    expect(one('<b>&\nx', 'VARYING').html).toContain(
      '&lt;b&gt;&amp;<br style="mso-data-placement:same-cell">x</td>',
    );
  });

  test('counts BLOBs', () => {
    expect(one({ blob: 'binary', size: 9 }, 'BLOB').blobs).toBe(1);
  });
});
