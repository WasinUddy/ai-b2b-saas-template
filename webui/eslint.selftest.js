import assert from 'node:assert/strict'
import path from 'node:path'
import { ESLint } from 'eslint'

const root = import.meta.dirname
const eslint = new ESLint({ cwd: root })

const highComplexityFn = [
  'export function complex(x: number): number {',
  `  return ${Array.from({ length: 16 }, (_, i) => `x === ${i} ? ${i} : `).join('')}0`,
  '}',
  '',
].join('\n')

const deepNestingFn = [
  'export function deep(a: boolean): number {',
  '  if (a) { if (a) { if (a) { if (a) { if (a) { return 1 } } } } }',
  '  return 0',
  '}',
  '',
].join('\n')

const longFn = [
  'export function tooLong(): number {',
  '  let total = 0',
  ...Array.from({ length: 60 }, (_, i) => `  total += ${i + 1}`),
  '  return total',
  '}',
  '',
].join('\n')

const cases = [
  {
    name: 'blocks @/services/apiClient in pages/',
    file: 'src/pages/HomePage.tsx',
    code: "import { apiClient } from '@/services/apiClient'\nexport const v = Boolean(apiClient)\n",
    expectedRule: 'import-x/no-restricted-paths',
  },
  {
    name: 'blocks relative ../services/apiClient in app/',
    file: 'src/app/App.tsx',
    code: "import { apiClient } from '../services/apiClient'\nexport const v = Boolean(apiClient)\n",
    expectedRule: 'import-x/no-restricted-paths',
  },
  {
    name: 'blocks openapi-fetch outside services/ and hooks/',
    file: 'src/pages/HomePage.tsx',
    code: "import createClient from 'openapi-fetch'\nexport const v = Boolean(createClient)\n",
    expectedRule: 'no-restricted-imports',
  },
  {
    name: 'blocks openapi-react-query outside services/ and hooks/',
    file: 'src/pages/HomePage.tsx',
    code: "import createQueryClient from 'openapi-react-query'\nexport const v = Boolean(createQueryClient)\n",
    expectedRule: 'no-restricted-imports',
  },
  {
    name: 'allows @/services/apiClient in hooks/',
    file: 'src/hooks/useHealth.ts',
    code: "import { apiQueryClient } from '@/services/apiClient'\nexport const v = Boolean(apiQueryClient)\n",
    expectedRule: null,
  },
  {
    name: 'allows ./apiClient in services/',
    file: 'src/services/queryClient.ts',
    code: "import { apiClient } from './apiClient'\nexport const v = Boolean(apiClient)\n",
    expectedRule: null,
  },
  {
    name: 'blocks upward layer import from hooks/ into pages/',
    file: 'src/hooks/useHealth.ts',
    code: "import { HomePage } from '@/pages/HomePage'\nexport const v = Boolean(HomePage)\n",
    expectedRule: 'import-x/no-restricted-paths',
  },
  {
    name: 'blocks raw fetch outside apiClient.ts',
    file: 'src/hooks/useHealth.ts',
    code: "export async function bad(): Promise<Response> { return fetch('/healthz') }\n",
    expectedRule: 'no-restricted-globals',
  },
  {
    name: 'enforces complexity <= 15',
    file: 'src/pages/HomePage.tsx',
    code: highComplexityFn,
    expectedRule: 'complexity',
  },
  {
    name: 'enforces max-depth <= 4',
    file: 'src/pages/HomePage.tsx',
    code: deepNestingFn,
    expectedRule: 'max-depth',
  },
  {
    name: 'enforces max-lines-per-function <= 60 on production files',
    file: 'src/pages/HomePage.tsx',
    code: longFn,
    expectedRule: 'max-lines-per-function',
  },
  {
    name: 'exempts test files from max-lines-per-function',
    file: 'src/app/routes.test.tsx',
    code: longFn,
    expectedRule: null,
  },
  {
    name: 'blocks non-null assertions',
    file: 'src/pages/HomePage.tsx',
    code: 'const x: string | undefined = undefined\nexport const v = x!\n',
    expectedRule: '@typescript-eslint/no-non-null-assertion',
  },
  {
    name: 'requires exhaustive switch on unions',
    file: 'src/pages/HomePage.tsx',
    code: [
      "type Mode = 'a' | 'b'",
      'export function pick(mode: Mode): number {',
      '  switch (mode) { case "a": return 1 }',
      '}',
      '',
    ].join('\n'),
    expectedRule: '@typescript-eslint/switch-exhaustiveness-check',
  },
  {
    name: 'blocks console in production src/',
    file: 'src/pages/HomePage.tsx',
    code: "console.log('x')\nexport const v = 1\n",
    expectedRule: 'no-console',
  },
  {
    name: 'blocks type assertions in production src/',
    file: 'src/pages/HomePage.tsx',
    code: "const v = 'x' as string\nexport const out = v\n",
    expectedRule: '@typescript-eslint/consistent-type-assertions',
  },
  {
    name: 'allows type assertions in test files',
    file: 'src/app/routes.test.tsx',
    code: "const v = 'x' as string\nexport const out = v\n",
    expectedRule: null,
  },
  {
    name: 'blocks line narration comments',
    file: 'src/pages/HomePage.tsx',
    code: '// narrating the obvious\nexport const v = 1\n',
    expectedRule: 'local/no-comments',
  },
  {
    name: 'blocks JSDoc and block comments',
    file: 'src/pages/HomePage.tsx',
    code: '/** Returns one. */\nexport function one(): number { return 1 }\n',
    expectedRule: 'local/no-comments',
  },
  {
    name: 'blocks JSX comments',
    file: 'src/pages/HomePage.tsx',
    code: 'export function View() { return <div>{/* banner */}ok</div> }\n',
    expectedRule: 'local/no-comments',
  },
  {
    name: 'blocks empty why comments',
    file: 'src/pages/HomePage.tsx',
    code: '// why:\nexport const v = 1\n',
    expectedRule: 'local/no-comments',
  },
  {
    name: 'allows explicit why external-constraint comments and prettier-ignore',
    file: 'src/pages/HomePage.tsx',
    code: '// why: Safari EventSource drops trailing frame without LF\n// prettier-ignore\nexport const v = 1\n',
    expectedRule: null,
  },
]

for (const testCase of cases) {
  const [result] = await eslint.lintText(testCase.code, {
    filePath: path.join(root, testCase.file),
  })
  const triggered = result.messages.map((m) => m.ruleId)
  if (testCase.expectedRule === null) {
    assert.deepEqual(
      triggered,
      [],
      `eslint selftest "${testCase.name}" expected clean lint, got: ${JSON.stringify(result.messages)}`,
    )
  } else {
    assert.ok(
      triggered.includes(testCase.expectedRule),
      `eslint selftest "${testCase.name}" expected rule "${testCase.expectedRule}", got: ${JSON.stringify(triggered)}`,
    )
  }
}
