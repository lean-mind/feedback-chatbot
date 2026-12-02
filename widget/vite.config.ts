import path from 'node:path'
import { fileURLToPath } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'

const widgetDirectory = path.dirname(fileURLToPath(import.meta.url))

// `npm run build` produces dist/sirvi-feedback.js: one self-contained script (Vue, styles and
// mascot included) that any web page can load with a <script> tag.
// `npm run dev` serves index.html, a demo page that embeds the widget like a course would.
export default defineConfig(({ command, mode }) => {
  const env = loadEnv(mode, widgetDirectory, '')
  return {
    plugins: [vue()],
    // Library builds do not replace process.env; the browser bundle needs it inlined.
    define:
      command === 'build' ? { 'process.env.NODE_ENV': JSON.stringify('production') } : undefined,
    server: {
      host: '127.0.0.1',
      port: 5180,
      proxy: {
        '/api/feedback': env.FEEDBACK_SERVER_URL || 'http://127.0.0.1:8080',
      },
    },
    build: {
      outDir: path.join(widgetDirectory, 'dist'),
      emptyOutDir: true,
      sourcemap: false,
      lib: {
        entry: path.join(widgetDirectory, 'src', 'widget-entry.ts'),
        name: 'SirviFeedbackBundle',
        formats: ['iife'],
        fileName: () => 'sirvi-feedback.js',
      },
    },
    test: {
      environment: 'jsdom',
      include: ['src/**/*.test.ts'],
      // The widget ships its CSS inside the shadow root; process it so tests can assert it.
      css: { include: [/src\//] },
    },
  }
})
