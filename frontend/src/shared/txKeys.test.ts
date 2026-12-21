import { describe, expect, test } from 'vitest';

import { txKey } from './txKeys';

const none = { ctrlKey: false, altKey: false, shiftKey: false, metaKey: false };

describe('txKey', () => {
  test.each([
    ['Ctrl+Alt+C', { ...none, ctrlKey: true, altKey: true, code: 'KeyC' }, 'commit'],
    ['Ctrl+Alt+R', { ...none, ctrlKey: true, altKey: true, code: 'KeyR' }, 'rollback'],
    ['Ctrl+R', { ...none, ctrlKey: true, code: 'KeyR' }, undefined],
    ['Alt+R', { ...none, altKey: true, code: 'KeyR' }, undefined],
    [
      'Ctrl+Alt+Shift+R',
      { ...none, ctrlKey: true, altKey: true, shiftKey: true, code: 'KeyR' },
      undefined,
    ],
    [
      'Ctrl+Alt+Meta+C',
      { ...none, ctrlKey: true, altKey: true, metaKey: true, code: 'KeyC' },
      undefined,
    ],
    ['Ctrl+Alt+X', { ...none, ctrlKey: true, altKey: true, code: 'KeyX' }, undefined],
  ])('%s', (_, keys, want) => {
    expect(txKey(keys)).toBe(want);
  });
});
