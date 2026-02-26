import { defineConfig, searchForWorkspaceRoot } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    host: true,
    fs: {
      allow: [
        searchForWorkspaceRoot(process.cwd()),
        path.resolve(process.cwd(), '..'), // allow sibling repos
        '/Users/brianbarrecchia/repos/polymarket', // fix absolute env.mjs path seen in dev logs
      ],
    },
  },
});
