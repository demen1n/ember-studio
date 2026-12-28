import { expect, test } from 'vitest';

import { meta } from '../../wailsjs/go/models';
import { restored, toEdit } from './edit';

const routine = (stamp: string, extra: object = {}) =>
  meta.Routine.createFrom({
    kind: 'package',
    name: 'PK',
    stamp,
    parts: [
      { title: 'Заголовок', sql: 'head' },
      { title: 'Тело', sql: 'body' },
    ],
    ...extra,
  });

test('edits come back over the version they were made from', () => {
  const edit = toEdit(routine('1'), { parts: ['head!', 'body'] });
  const got = restored(routine('1'), edit);
  expect(got.source.parts).toEqual(['head!', 'body']);
  expect(got.view).toBeUndefined();
  expect(got.note).not.toContain('изменили');
});

test('a version changed meanwhile keeps the old stamp, a compile tells about it', () => {
  const got = restored(routine('2'), { stamp: '1', parts: ['head!'] });
  expect(got.base.stamp).toBe('1');
  expect(got.source.parts).toEqual(['head!', 'body']);
  expect(got.note).toContain('изменили на сервере');
});

test('a trigger comes back in the view it was edited in', () => {
  const trigger = { name: 'T', position: 3 };
  const r = routine('1', { trigger, parts: [{ title: 'Тело', sql: 'as' }] });
  const form = meta.TriggerForm.createFrom({ ...trigger, position: 7 });
  const got = restored(r, toEdit(r, { parts: ['as'], form }));
  expect(got.view).toBe('form');
  expect(got.source.form?.position).toBe(7);
  expect(restored(r, toEdit(r, { parts: ['create trigger'] })).view).toBe('text');
});
