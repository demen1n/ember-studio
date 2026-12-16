import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

import { bundledDompurify } from './src/monaco/dompurify';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: [{ find: bundledDompurify, replacement: 'dompurify' }],
  },
  build: {
    // Monaco is large by design; it is bundled into the exe, not downloaded.
    chunkSizeWarningLimit: 5000,
  },
});
