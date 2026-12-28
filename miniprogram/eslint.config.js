// 代码检查：TypeScript 推荐规则 + 分层依赖方向（见 docs/specs/0001-miniprogram-foundation.md 第 10 节）。
import js from '@eslint/js'
import tseslint from 'typescript-eslint'

// 每一层禁止引用的目录（按 import 路径匹配）。
const layer = (files, banned) => ({
  files,
  rules: {
    'no-restricted-imports': ['error', {
      patterns: banned.map((dir) => ({
        group: [`**/${dir}`, `**/${dir}/**`],
        message: `分层规则：这一层不能引用 ${dir}（依赖方向：页面 → 业务组件 → 基础组件 → services/stores → utils/config）`,
      })),
    }],
  },
})

const upper = ['pages', 'packages', 'player']

export default tseslint.config(
  { ignores: ['node_modules/**', 'typings/**', 'e2e/screenshots/**'] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    languageOptions: {
      globals: { wx: 'readonly', getApp: 'readonly', getCurrentPages: 'readonly', App: 'readonly', Page: 'readonly', Component: 'readonly', Behavior: 'readonly', requirePlugin: 'readonly', console: 'readonly', setTimeout: 'readonly', clearTimeout: 'readonly', setInterval: 'readonly', clearInterval: 'readonly' },
    },
    rules: {
      '@typescript-eslint/no-unused-vars': ['error', { argsIgnorePattern: '^_' }],
      '@typescript-eslint/consistent-type-imports': 'error',
      'no-console': ['error', { allow: ['warn', 'error'] }],
      eqeqeq: ['error', 'always'],
    },
  },
  layer(['src/components/biz/**/*.ts'], upper),
  layer(['src/components/base/**/*.ts'], [...upper, 'components/biz', 'services', 'stores']),
  layer(['src/services/**/*.ts', 'src/stores/**/*.ts'], [...upper, 'components']),
  layer(['src/utils/**/*.ts', 'src/config/**/*.ts', 'src/styles/**/*.ts'], [...upper, 'components', 'services', 'stores']),
  {
    files: ['e2e/**/*.mjs', 'scripts/**/*.mjs', 'tests/**/*.ts'],
    languageOptions: { globals: { process: 'readonly', console: 'readonly', Buffer: 'readonly', fetch: 'readonly', setTimeout: 'readonly', AbortSignal: 'readonly', URLSearchParams: 'readonly' } },
    rules: { 'no-console': 'off' },
  },
)
