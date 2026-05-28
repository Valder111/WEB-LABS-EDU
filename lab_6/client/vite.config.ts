import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  // @huggingface/transformers тянет за собой onnxruntime-web с WASM/SharedArrayBuffer.
  optimizeDeps: {
    exclude: ['@huggingface/transformers', 'onnxruntime-web'],
  },
  worker: {
    format: 'es',
  },
  server: {
    proxy: {
      // Чтобы в Network видно было fetch на /api через dev-proxy
      '/api': {
        target: 'http://localhost:8000',
        changeOrigin: true,
      },
      // Временный static proxy для картинок
      '/static': {
        target: 'http://localhost:8000',
        changeOrigin: true,
      },
    },
  },
})
