import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    proxy: {
      '/api/users': 'http://localhost:8081',
      '/api/tickets': 'http://localhost:8082',
      '/api/bookings': 'http://localhost:8082',
    }
  }
})
