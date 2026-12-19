import { expect, test, vi } from 'vitest';

import { latestOnly } from './latest';

test('calls during a run become one more run', async () => {
  const ends: (() => void)[] = [];
  const job = vi.fn(() => new Promise<void>((resolve) => ends.push(resolve)));
  const run = latestOnly(job);

  run();
  run();
  run();
  expect(job).toHaveBeenCalledTimes(1);

  ends[0]?.();
  await vi.waitFor(() => {
    expect(job).toHaveBeenCalledTimes(2);
  });
  ends[1]?.();
  await new Promise((resolve) => setTimeout(resolve));
  expect(job).toHaveBeenCalledTimes(2);

  run();
  expect(job).toHaveBeenCalledTimes(3);
});
