# miniprogram/AGENTS.md — 小程序说明

技术栈：原生微信小程序 + TypeScript + Sass（由微信开发者工具编译，`useCompilerPlugins`），不使用 uni-app、Taro 等框架。
播放使用微信官方短剧播放器插件（AppID `wx94a6522b1d640c3b`），付费使用微信虚拟支付。写这两块之前先读 `docs/wechat/player-plugin.md` 和 `docs/wechat/virtual-payment.md`。

## 目录结构（规划，按此创建）

```
miniprogram/
├── project.config.json      开发者工具项目配置：miniprogramRoot 指向 src/
├── package.json             typecheck / lint / test / e2e 等脚本（Node 只用于开发，不进代码包）
├── tsconfig.json
├── typings/                 类型声明：api.gen.d.ts（由 openapi.yaml 生成，不要手改）、播放器插件类型（自己维护）
├── icons/                   图标源文件（SVG，只用黑色），npm run gen:icons 生成 ui-icon 的样式
├── src/                     小程序源码根目录
│   ├── app.ts / app.json / app.scss
│   ├── pages/               主包页面，只放底部 Tab：feed(推荐)、theater(剧场)、follow(追剧)、mine(我的)
│   ├── packages/            分包，其他页面都放这里：search、ranking、drama-detail、recharge、member、history、settings ……
│   ├── player/              播放器插件接入：解锁回调、充值弹窗组件 charge-dialog、数据上报
│   ├── components/
│   │   ├── base/            基础组件（ui- 前缀），不含业务、不调接口
│   │   └── biz/             业务基础组件：剧卡片、选集、充值面板……
│   ├── config/              env.ts：各环境后端地址
│   ├── services/
│   │   ├── request.ts       wx.request 封装：按小程序版本切换后端地址、带登录态、统一错误处理
│   │   └── <领域>.ts         按领域封装的接口调用，例如 drama.ts、wallet.ts
│   ├── stores/              全局状态（登录态、用户、余额）
│   ├── styles/              设计变量：颜色、字号、间距、圆角
│   ├── utils/
│   └── assets/              少量图标；大图不要放进代码包
├── tests/                   单元测试（纯函数、services）
└── e2e/                     自动化测试与截图脚本（miniprogram-automator）
```

每个页面或组件一个目录，固定四个文件：`index.ts`、`index.wxml`、`index.scss`、`index.json`。

全局基础层（设计变量、请求、登录态、状态、基础组件、分页列表、错误提示）的设计见 `docs/specs/0001-miniprogram-foundation.md`，写页面前先读。依赖方向：`pages / packages / player → components/biz → components/base → services / stores → utils / config / styles`。

## 规则

- **代码包体积**：主包不超过 2MB，只放 4 个 Tab 页面；其他页面一律放分包。封面等图片走网络地址，不打进代码包。
- **样式**：尺寸用 `rpx`；颜色、字号、间距只能引用 `src/styles/` 里的变量，不要写死。
- **接口**：只通过 `services/` 调后端；请求和返回的类型来自 `typings/api.gen.d.ts`（用 `import type` 引用），不要手写重复的类型。
- **后端地址**：用 `wx.getAccountInfoSync().miniProgram.envVersion` 区分 `develop` / `trial` / `release`，分别对应本地、测试、正式后端。
- **不在前端做判断的事**：哪一集已解锁、余额、会员是否有效，都以后端返回为准。播放器的解锁数据由后端加密后下发，前端只负责转交。
- **支付**：调用虚拟支付所需的签名参数全部由后端生成，前端不保存任何密钥。
- **调试注意**：用开发者工具调试插件时，`app.json` 里不要开启 `"lazyCodeLoading": "requiredComponents"`，否则可能黑屏或报插件模块未定义。

## 验证（完成前必须做）

```bash
npm run typecheck     # tsc --noEmit
npm run lint          # ESLint
npm test              # 单元测试
npm run e2e           # 自动化：打开页面、点击、截图（需要开发者工具已登录并开启服务端口）
```

e2e 会自动找到正在运行的开发者工具的服务端口（开发者工具可能有多个用户目录，各自记录端口），找不到时用 `WECHAT_IDE_PORT` 指定。

界面改动后，运行 e2e 截图，截图保存在 `e2e/screenshots/`（不提交到仓库），用图片查看工具检查效果是否符合设计。

## 需要人来做

- 微信扫码登录开发者工具，并在「设置 → 安全设置」打开服务端口（只需一次）。
- 真机预览扫码；虚拟支付等只能在真机上测试的功能，请用户在手机上确认。
