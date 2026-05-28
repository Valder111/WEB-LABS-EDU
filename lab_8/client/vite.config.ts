import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  // HTTPS-DEPLOY-LOGIC: VITE_BASE_URL только для prod-сборки (подкаталог/CDN). Dev не затрагивает.
  const base = (env.VITE_BASE_URL ?? '').trim() || '/'

  return {
  base,
  plugins: [react()],
  // @huggingface/transformers тянет за собой onnxruntime-web с WASM/SharedArrayBuffer.
  optimizeDeps: {
    exclude: ['@huggingface/transformers', 'onnxruntime-web'],
  },
  worker: {
    format: 'es',
  },
  server: {
    // HTTPS-DEPLOY-LOGIC: локальная разработка — только HTTP; prod TLS на reverse proxy
    proxy: {
      '/api': {
        target: 'http://localhost:8000',
        changeOrigin: true,
      },
      '/static': {
        target: 'http://localhost:8000',
        changeOrigin: true,
      },
    },
  },
  }
})
