import { expect, test, vi } from 'vitest';

import { api } from '../../wailsjs/go/models';
import { objectEntries } from './entries';

test('objectEntries: objects and routines of packages', () => {
  const open = vi.fn();
  const tree = api.Explorer.createFrom({
    groups: [
      { kind: 'trigger', title: 'Триггеры', items: [{ name: 'T_BI', detail: 'CLIENTS' }] },
      {
        kind: 'package',
        title: 'Пакеты',
        items: [{ name: 'PK', system: true, members: [{ kind: 'function', name: 'F' }] }],
      },
    ],
  });
  const got = objectEntries(tree, [], open);
  expect(got.map((e) => [e.label, e.detail, e.last ?? false])).toEqual([
    ['T_BI', 'триггер, CLIENTS', false],
    ['PK', 'пакет', true],
    ['PK.F', 'функция пакета', true],
  ]);
  got[2]?.run();
  expect(open).toHaveBeenCalledWith(
    'package',
    'PK',
    expect.objectContaining({ member: { kind: 'function', name: 'F' } }),
  );
});
