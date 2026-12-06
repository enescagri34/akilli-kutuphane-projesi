import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      // /api ile başlayan istekler Go backend'e gider
      '/api': 'http://localhost:8080',
    },
  },
})
