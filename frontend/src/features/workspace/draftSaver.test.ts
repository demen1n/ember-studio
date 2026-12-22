import { afterEach, beforeEach, expect, test, vi } from 'vitest';

import { DraftSaver } from './draftSaver';

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

test('saves the last change once after the delay', async () => {
  const save = vi.fn(() => Promise.resolve());
  const s = new DraftSaver<string>(save, 800);
  s.schedule('p1', () => 'a');
  await vi.advanceTimersByTimeAsync(500);
  s.schedule('p1', () => 'b');
  await vi.advanceTimersByTimeAsync(500);
  expect(save).not.toHaveBeenCalled();
  await vi.advanceTimersByTimeAsync(300);
  expect(save.mock.calls).toEqual([['p1', 'b']]);
});

test('flush saves every profile at once, and only once', async () => {
  const save = vi.fn((id: string) =>
    id === 'p1' ? Promise.reject(new Error('disk')) : Promise.resolve(),
  );
  const s = new DraftSaver<string>(save, 800);
  s.schedule('p1', () => 'a');
  s.schedule('p2', () => 'b');
  await s.flush();
  await vi.advanceTimersByTimeAsync(1000);
  expect(save.mock.calls).toEqual([
    ['p1', 'a'],
    ['p2', 'b'],
  ]);
});
