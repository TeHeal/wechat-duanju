// 原生接口（确认框、导航栏、下拉刷新等）不支持 CSS 变量，只能传颜色值，统一从这里取。
// 必须与 tokens.scss 同名变量一致，tests/guards.test.ts 会核对。
export const palette = {
  primary: '#ff5c8a', // --color-primary
  danger: '#f04e5e', // --color-danger
  bg: '#fbf6f8', // --color-bg
  surface: '#ffffff', // --color-surface
  text1: '#2a1c22', // --color-text-1
  text3: '#9a8a91', // --color-text-3
  immersiveBg: '#000000', // --immersive-bg
} as const
