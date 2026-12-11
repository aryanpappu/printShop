import inertia from '@inertiajs/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { configDefaults, defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig(({ isSsrBuild }) => ({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'playwright-report/**', 'test-results/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'playwright-report/**', 'test-results/**'],
    },
    // e2e/ holds the Playwright browser tests (npm run e2e), not unit tests.
    test: {
        exclude: [...configDefaults.exclude, 'e2e/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
    ]),
    ssr: isSsrBuild ? { noExternal: true } : undefined,
    // The English and Nepali messages (resources/js/i18n) go in a chunk of
    // their own: every page needs them, and they change on their own.
    build: isSsrBuild
        ? undefined
        : {
              rolldownOptions: {
                  output: {
                      codeSplitting: {
                          groups: [{ name: 'messages', test: /resources[\\/]js[\\/]i18n[\\/](en|ne)\.ts$/ }],
                      },
                  },
              },
          },
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
}));
