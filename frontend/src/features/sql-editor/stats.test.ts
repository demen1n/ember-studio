import { expect, test } from 'vitest';

import { fb } from '../../wailsjs/go/models';
import { statsSummary } from './stats';

const stats = (s: Partial<fb.Stats>) =>
  fb.Stats.createFrom({ fetches: 0, reads: 0, seqReads: 0, idxReads: 0, ...s });

test('statsSummary names only what there was', () => {
  expect(statsSummary(undefined)).toBe('');
  expect(statsSummary(stats({ fetches: 7, idxReads: 2 }))).toBe('fetches 7 · indexed 2');
  expect(statsSummary(stats({ fetches: 7, seqReads: 5, reads: 1 }))).toBe(
    'fetches 7 · indexed 0 · natural 5 · reads 1',
  );
});
