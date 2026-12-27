import { describe, expect, test } from 'vitest';

import { meta } from '../../wailsjs/go/models';
import { formWith, summary, toggleEvent, withKind } from './trigger';

const form = (type: object, patch: object = {}) =>
  meta.TriggerForm.createFrom({
    name: 'TR',
    table: 'T',
    active: true,
    position: 3,
    type: { kind: 0, phase: 'AFTER', events: ['INSERT', 'UPDATE'], any: false, ...type },
    ...patch,
  });

test.each<[string, meta.TriggerForm]>([
  ['-- TR FOR T ACTIVE AFTER INSERT OR UPDATE POSITION 3', form({})],
  ['-- TR FOR T INACTIVE AFTER INSERT OR UPDATE POSITION 3', form({}, { active: false })],
  [
    '-- TR FOR T ACTIVE AFTER INSERT OR UPDATE POSITION 3 SQL SECURITY DEFINER',
    form({}, { security: 'DEFINER' }),
  ],
  ['-- TR ACTIVE ON CONNECT POSITION 3', form({ kind: 1, phase: '', events: ['CONNECT'] })],
  ['-- TR ACTIVE AFTER ANY DDL STATEMENT POSITION 3', form({ kind: 2, events: [], any: true })],
  ['-- TR ACTIVE AFTER DROP TABLE POSITION 3', form({ kind: 2, events: ['DROP TABLE'] })],
])('summary %s', (want, f) => {
  expect(summary(f)).toBe(want);
});

test.each<[string[], string, string[]]>([
  [['DELETE'], 'INSERT', ['INSERT', 'DELETE']], // the order is fixed
  [['INSERT', 'DELETE'], 'INSERT', ['DELETE']],
  [['INSERT'], 'INSERT', []],
])('toggleEvent %j, %s', (events, ev, want) => {
  expect(toggleEvent(events, ev)).toEqual(want);
});

describe('withKind', () => {
  test.each<[number, object, object]>([
    [0, { kind: 1, phase: '', events: ['CONNECT'] }, { phase: 'BEFORE', events: ['INSERT'] }],
    [0, { kind: 2, phase: 'AFTER', any: true }, { phase: 'AFTER', events: ['INSERT'], any: false }],
    [1, {}, { phase: '', events: ['CONNECT'], any: false }],
    [2, {}, { phase: 'AFTER', events: [], any: true }],
  ])('to %i from %j', (kind, from, want) => {
    const f = form(from);
    const got = withKind(f, kind);
    expect(got.type).toMatchObject({ kind, ...want });
    expect([got.name, got.position]).toEqual(['TR', 3]);
    expect(f.type).toMatchObject(from);
  });
});

test('formWith changes a copy', () => {
  const f = form({});
  expect(formWith(f, { position: 0, active: false })).toMatchObject({
    name: 'TR',
    position: 0,
    active: false,
  });
  expect(f.position).toBe(3);
});

test('a change of another field keeps SQL SECURITY', () => {
  const f = form({}, { security: 'INVOKER' });
  expect(formWith(f, { active: false }).security).toBe('INVOKER');
});
