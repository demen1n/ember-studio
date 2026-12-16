import { expect, test } from 'vitest';

import domSanitize from '../../node_modules/monaco-editor/esm/vs/base/browser/domSanitize.js?raw';
import { bundledDompurify } from './dompurify';

// A Monaco update that moves the file would silently bring its copy back.
test('the alias matches the import in Monaco', () => {
  const imports = [...domSanitize.matchAll(/from '([^']*purify[^']*)'/g)].map((m) => m[1]);
  expect(imports).toHaveLength(1);
  expect(imports[0]).toMatch(bundledDompurify);
});
