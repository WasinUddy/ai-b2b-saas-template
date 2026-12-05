import js from '@eslint/js'
import prettier from 'eslint-config-prettier'
import { createTypeScriptImportResolver } from 'eslint-import-resolver-typescript'
import { importX } from 'eslint-plugin-import-x'
import jsxA11y from 'eslint-plugin-jsx-a11y'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import globals from 'globals'
import tseslint from 'typescript-eslint'

const isAllowedComment = (comment) => {
  const trimmed = comment.value.trim()
  if (trimmed === 'prettier-ignore') {
    return true
  }
  if (comment.type !== 'Line') {
    return false
  }
  if (comment.value.startsWith('/ <reference ')) {
    return true
  }
  return /^why:\s+\S/.test(trimmed)
}

const noCommentsPlugin = {
  rules: {
    'no-comments': {
      meta: {
        type: 'problem',
        docs: {
          description:
            'Disallow comments; make code self-explanatory or encode constraints in types, tests, or lints.',
        },
        schema: [],
      },
      create(context) {
        return {
          Program() {
            for (const comment of context.sourceCode.getAllComments()) {
              if (isAllowedComment(comment)) {
                continue
              }
              context.report({
                loc: comment.loc,
                message:
                  'Comments are banned. Make code self-explanatory, encode constraints in types/tests/lints, or use `// why: <external constraint>` for unchangeable third-party or platform quirks.',
              })
            }
          },
        }
      },
    },
  },
}

const forbid = (target, froms) =>
  froms.map((from) => ({
    target: `./src/${target}`,
    from: `./src/${from}`,
    message: `${target} must not import from ${from}. See README "Layering".`,
  }))

const layerZones = [
  ...forbid('types', ['services', 'hooks', 'components', 'features', 'pages', 'app']),
  ...forbid('services', ['hooks', 'components', 'features', 'pages', 'app']),
  ...forbid('hooks', ['components', 'features', 'pages', 'app']),
  ...forbid('components', ['features', 'pages', 'app']),
  ...forbid('features', ['pages', 'app']),
  ...forbid('pages', ['app']),
]

const featureBarrelPattern = {
  regex: '^@/features/[^/]+/.+',
  message: 'Import a feature through its index.ts: "@/features/<name>".',
}

const apiClientMessage =
  'Call local backend APIs through the OpenAPI-typed client in "@/services/apiClient" (generated via "make generate"). Do not call fetch or EventSource directly.'

const apiClientLayerMessage =
  'Direct apiClient imports are restricted to src/services/ and src/hooks/. Expose server state through TanStack Query hooks in src/hooks/.'

export default tseslint.config(
  { ignores: ['dist', 'coverage', '.vitest', 'src/types/api.gen.ts'] },
  {
    linterOptions: {
      reportUnusedDisableDirectives: 'error',
    },
  },
  {
    files: ['**/*.{js,ts,tsx}'],
    plugins: {
      local: noCommentsPlugin,
    },
    rules: {
      'local/no-comments': 'error',
    },
  },
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommendedTypeChecked,
      tseslint.configs.stylisticTypeChecked,
      reactHooks.configs.flat.recommended,
      reactRefresh.configs.vite,
      jsxA11y.flatConfigs.recommended,
      importX.flatConfigs.typescript,
    ],
    languageOptions: {
      globals: globals.browser,
      parserOptions: {
        projectService: true,
        tsconfigRootDir: import.meta.dirname,
      },
    },
    settings: {
      'import-x/resolver-next': [
        createTypeScriptImportResolver({
          project: `${import.meta.dirname}/tsconfig.json`,
        }),
      ],
    },
    rules: {
      '@typescript-eslint/ban-ts-comment': 'error',
      '@typescript-eslint/no-non-null-assertion': 'error',
      '@typescript-eslint/switch-exhaustiveness-check': 'error',
      '@typescript-eslint/no-explicit-any': 'error',
      complexity: ['error', { max: 15 }],
      'max-depth': ['error', { max: 4 }],
      'max-lines-per-function': ['error', { max: 60, skipBlankLines: true, skipComments: true }],
      'import-x/no-cycle': 'error',
      'import-x/no-restricted-paths': [
        'error',
        {
          basePath: import.meta.dirname,
          zones: layerZones,
        },
      ],
      'no-restricted-imports': [
        'error',
        {
          patterns: [featureBarrelPattern],
        },
      ],
    },
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    ignores: ['src/services/**', 'src/hooks/**', 'src/**/*.test.{ts,tsx}', 'src/test/**'],
    rules: {
      'import-x/no-restricted-paths': [
        'error',
        {
          basePath: import.meta.dirname,
          zones: [
            ...layerZones,
            {
              target: './src',
              from: './src/services/apiClient.ts',
              message: apiClientLayerMessage,
            },
          ],
        },
      ],
      'no-restricted-imports': [
        'error',
        {
          paths: [
            { name: 'openapi-fetch', message: apiClientLayerMessage },
            { name: 'openapi-react-query', message: apiClientLayerMessage },
          ],
          patterns: [
            featureBarrelPattern,
            {
              regex: '(^|/)services/apiClient(\\.[cm]?tsx?)?$',
              message: apiClientLayerMessage,
            },
          ],
        },
      ],
    },
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    ignores: ['src/services/apiClient.ts', 'src/**/*.test.{ts,tsx}', 'src/test/**'],
    rules: {
      'no-restricted-globals': [
        'error',
        { name: 'fetch', message: apiClientMessage },
        { name: 'EventSource', message: apiClientMessage },
      ],
      'no-restricted-properties': [
        'error',
        { object: 'window', property: 'fetch', message: apiClientMessage },
        { object: 'globalThis', property: 'fetch', message: apiClientMessage },
        { object: 'window', property: 'EventSource', message: apiClientMessage },
        { object: 'globalThis', property: 'EventSource', message: apiClientMessage },
      ],
    },
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    ignores: ['src/**/*.test.{ts,tsx}', 'src/test/**'],
    rules: {
      'no-console': 'error',
      '@typescript-eslint/consistent-type-assertions': ['error', { assertionStyle: 'never' }],
    },
  },
  {
    files: ['src/**/*.test.{ts,tsx}', 'src/test/**/*.{ts,tsx}'],
    rules: {
      'max-lines-per-function': 'off',
    },
  },
  {
    files: ['*.js', '*.ts'],
    languageOptions: { globals: globals.node },
  },
  {
    files: ['e2e/**/*.ts'],
    languageOptions: { globals: globals.node },
    rules: {
      'no-empty-pattern': 'off',
      'react-hooks/rules-of-hooks': 'off',
      'react-hooks/exhaustive-deps': 'off',
    },
  },
  {
    files: ['e2e/**/*.e2e.ts'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [
            {
              name: '@playwright/test',
              message:
                'Import test and expect from ./fixtures.ts so console errors, page errors, and axe-core violations fail the run.',
            },
          ],
        },
      ],
    },
  },
  prettier,
)
