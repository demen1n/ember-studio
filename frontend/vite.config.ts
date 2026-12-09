import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  build: {
    // Monaco is large by design; it is bundled into the exe, not downloaded.
    chunkSizeWarningLimit: 5000,
  },
});
