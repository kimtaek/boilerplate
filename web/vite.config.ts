import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// Development stays same-origin, including the backend's gRPC-web Origin check.
const backend = process.env.DEV_PROXY_SERVER || 'http://127.0.0.1:18890';
export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: {
      '/boilerplate.api.v1.': {
        target: backend,
        changeOrigin: true,
        headers: { Origin: backend },
      },
    },
  },
});
