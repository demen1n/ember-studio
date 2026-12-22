import { expect, test } from 'vitest';

import { meta } from '../../wailsjs/go/models';
import { isDirty, routineText, type Source, viewOf } from './source';
import { formWith } from './trigger';

const header = {
  name: 'TR',
  table: 'T',
  active: true,
  type: { kind: 0, phase: 'BEFORE', events: ['INSERT'], any: false },
  position: 0,
};
const text = 'CREATE OR ALTER TRIGGER TR FOR T\nACTIVE BEFORE INSERT POSITION 0\nAS BEGIN END';
const routine = (patch: object) =>
  meta.Routine.createFrom({
    kind: 'trigger',
    name: 'TR',
    parts: [{ title: 'Тело', sql: 'AS BEGIN END' }],
    trigger: header,
    text,
    ...patch,
  });
const trigger = routine({});
const form = meta.TriggerForm.createFrom(header);

test('a trigger has two views', () => {
  expect(viewOf(trigger, 'text')).toEqual({ parts: [text] });
  expect(viewOf(trigger, 'form')).toEqual({ parts: ['AS BEGIN END'], form });
});

test('other sources look the same in both views', () => {
  const other = routine({ trigger: undefined, text: undefined });
  expect(viewOf(other, 'text')).toEqual(viewOf(other, 'form'));
  expect(viewOf(other, 'text').parts).toEqual(['AS BEGIN END']);
});

test.each<[string, boolean, Source, Source]>([
  ['same text', false, { parts: [text] }, { parts: [text] }],
  ['text changed', true, { parts: [text] }, { parts: [`${text} `] }],
  ['same form', false, viewOf(trigger, 'form'), viewOf(trigger, 'form')],
  [
    'form changed',
    true,
    { parts: ['A'], form },
    { parts: ['A'], form: formWith(form, { active: false }) },
  ],
])('isDirty: %s', (_, want, saved, now) => {
  expect(isDirty(saved, now)).toBe(want);
});

test('routineText puts the header of the form first', () => {
  expect(routineText(viewOf(trigger, 'text'))).toBe(text);
  expect(routineText(viewOf(trigger, 'form'))).toBe(
    '-- TR FOR T ACTIVE BEFORE INSERT POSITION 0\nAS BEGIN END',
  );
});
