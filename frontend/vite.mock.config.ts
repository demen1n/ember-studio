// Runs the interface in a browser with the made-up data of design/mock.js instead
// of the Go side: npx vite --config vite.mock.config.ts.
import { readFileSync } from 'node:fs';
import { mergeConfig } from 'vite';

import base from './vite.config';

const mock = readFileSync(new URL('../design/mock.js', import.meta.url), 'utf8');
const params = `const q = new URLSearchParams(location.search);
window.__theme ??= q.get('theme') ?? 'dark';
window.__dirty ??= q.has('dirty');`;

export default mergeConfig(base, {
  plugins: [
    {
      name: 'mock-backend',
      transformIndexHtml: () => [
        {
          tag: 'script',
          children: `${params}\nif (!window.go) {\n${mock}\n}`,
          injectTo: 'head-prepend',
        },
      ],
    },
  ],
});
