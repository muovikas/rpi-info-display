/// <reference types="vitest/config" />
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    // In development the Go backend runs separately on port 3000.
    // Forward /api/ calls to it. The trailing slash matters: "/api" would
    // also catch our own source files that start with "api".
    // BACKEND_URL lets a second copy run against another backend (testing).
    proxy: {
      '/api/': process.env.BACKEND_URL ?? 'http://127.0.0.1:3000',
    },
  },
  test: {
    include: ['src/**/*.test.ts'],
  },
})
