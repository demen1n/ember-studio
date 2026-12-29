import { expect, test } from 'vitest';

import { aboutText, updateText } from './model';

const system = { os: 'Windows 11 (10.0.26100)', arch: 'amd64', go: 'go1.27', webView: '143.0' };

test.each([
  [
    'Windows',
    system,
    'Ember Studio\nВерсия: v1.0.0\nСистема: Windows 11 (10.0.26100), amd64\nWebView2: 143.0\nGo: go1.27',
  ],
  [
    'macOS',
    { ...system, os: 'macOS 15.6', arch: 'arm64', webView: '' },
    'Ember Studio\nВерсия: v1.0.0\nСистема: macOS 15.6, arm64\nGo: go1.27',
  ],
])('the text to copy on %s', (_, sys, want) => {
  expect(aboutText({ version: 'v1.0.0', system: sys })).toBe(want);
});

test.each([
  [{ latest: 'v1.1.0', newer: true, known: true }, 'Вышла версия v1.1.0.'],
  [{ latest: 'v1.0.0', newer: false, known: true }, 'У вас последняя версия.'],
  [
    { latest: 'v1.0.0', newer: false, known: false },
    'Последняя версия: v1.0.0. У этой сборки нет номера, сравнить не с чем.',
  ],
])('the answer about a new version: %o', (info, want) => {
  expect(updateText(info)).toBe(want);
});
