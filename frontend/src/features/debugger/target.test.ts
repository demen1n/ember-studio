import { expect, test } from 'vitest';

import { blockTarget, routineTarget, sameTarget, targetName } from './target';

test.each([
  [routineTarget('procedure', 'P'), 'P'],
  [routineTarget('function', 'F', 'PK'), 'PK.F'],
  [blockTarget('execute block as begin end'), 'EXECUTE BLOCK'],
])('the name of %o', (target, want) => {
  expect(targetName(target)).toBe(want);
});

test.each([
  [routineTarget('function', 'F', 'PK'), routineTarget('function', 'F', 'PK'), true],
  [routineTarget('function', 'F', 'PK'), routineTarget('procedure', 'F', 'PK'), false],
  [routineTarget('function', 'F', 'PK'), routineTarget('function', 'F'), false],
  [blockTarget('a'), blockTarget('b'), false],
])('%o and %o', (a, b, want) => {
  expect(sameTarget(a, b)).toBe(want);
});
