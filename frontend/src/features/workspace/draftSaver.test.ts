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
  expect(await s.flush()).toEqual([new Error('disk')]);
  await vi.advanceTimersByTimeAsync(1000);
  expect(save.mock.calls).toEqual([
    ['p1', 'a'],
    ['p2', 'b'],
  ]);
});

test('a save waits for the one before it, and flush for both', async () => {
  const ends: (() => void)[] = [];
  const save = vi.fn(() => new Promise<void>((resolve) => ends.push(resolve)));
  const s = new DraftSaver<string>(save, 800);
  s.schedule('p1', () => 'a');
  await vi.advanceTimersByTimeAsync(800);
  s.schedule('p1', () => 'b');
  let flushed = false;
  const flush = s.flush().then(() => {
    flushed = true;
  });
  await vi.advanceTimersByTimeAsync(0);
  expect(save.mock.calls).toEqual([['p1', 'a']]);

  ends[0]?.();
  await vi.advanceTimersByTimeAsync(0);
  expect(save.mock.calls).toEqual([
    ['p1', 'a'],
    ['p1', 'b'],
  ]);
  expect(flushed).toBe(false);
  ends[1]?.();
  await flush;
});

test('a failed save is told and goes again with the next flush', async () => {
  const save = vi.fn(() => Promise.resolve()).mockRejectedValueOnce('disk full');
  const s = new DraftSaver<string>(save, 800);
  const told = vi.fn();
  s.subscribe(told);
  s.schedule('p1', () => 'a');
  await vi.advanceTimersByTimeAsync(800);
  expect(await s.flush()).toEqual([]);
  expect(await s.flush()).toEqual([]);
  expect(save).toHaveBeenCalledTimes(2);
  expect(told.mock.calls).toEqual([
    ['p1', 'disk full'],
    ['p1', undefined],
  ]);
});
