# 0008 视觉升级与公共组件补齐

- 状态：已确认（色系「蜜桃樱」、图标库 Solar 由用户选定，2026-12-26）
- 相关：`0001-miniprogram-foundation.md`（设计变量、组件分层）、`docs/product/design.md`（设计理念）

## 目标

1. 界面风格统一到设计理念「柔美 · 灵动 · 通透」，换成更有高级感、适合年轻用户的「蜜桃樱」色系。
2. 图标换成 Solar 圆润线性风格。
3. 把页面里重复手写的 UI 抽成公共组件，页面只做拼装。

## 色系「蜜桃樱」

浅色主题为主，推荐页和播放器保持沉浸深色。主色只用在五处：主操作、选中、进度、品牌标识、新剧角标。

| 角色 | 值 | 说明 |
|---|---|---|
| 主色 primary | `#ff5c8a` | 按下 `#e94877`，浅底 `#ffeaf1` |
| 辅助色 accent（丁香紫） | `#a77bff` | 浅底 `#f3edff`，只在渐变和少量点缀里出现 |
| 品牌渐变 | `#ff5c8a → #a77bff`（120°） | 只给主按钮、头像光环、品牌标识 |
| 柔和渐变 | `#ff7ea1 → #b08cff` | 装饰：页面顶部光晕、选中态描边 |
| 页面底 | `#fbf6f8` | 带一点暖粉的白，顶部叠一层主色光晕 |
| 卡片 / 弹层 | `#ffffff` | 浮层用半透明白 + 模糊（玻璃） |
| 文字 | `#2a1c22` / `#5b4a52` / `#9a8a91` / `#c9bcc2` | 暖调深色，不用纯黑 |
| 泡泡 | `#8c6bff`（渐变 `#c27bff → #7c5cf0`） | 浅底 `#f3edff`；归入粉紫一族，不用橙色，避免与主色抢视线 |
| 会员 | 深底 `#2b2026 → #5a4150`，香槟金 `#ebcb9c` | 浅底场景的会员字色 `#c79a5e` |
| 成功 / 警告 / 危险 | `#2bb673` / `#f5a524` / `#f04e5e` | 危险只用于收不回的操作 |

阴影带一点主色调（不用灰黑硬阴影）：卡片 `0 12rpx 40rpx rgba(122,60,90,.08)`，浮层 `0 20rpx 60rpx rgba(122,60,90,.14)`，主按钮光晕 `0 12rpx 32rpx rgba(255,92,138,.32)`。
圆角整体放大：12 / 20 / 28 / 40rpx 和胶囊。

## 图标

- 来源 Solar（480 Design，CC BY 4.0，见仓库根目录 `NOTICE`），从 Iconify 取 SVG 放进 `miniprogram/icons/`，仍由 `npm run gen:icons` 生成 `ui-icon`。
- 默认 Linear（1.5 线宽、圆角端点）；Tab 选中态等强调场景用 Bold Duotone（mask 保留透明度，单色也能出双色层次）。
- `ui-icon` 增加 `gradient` 属性：图标填品牌渐变，只用于少量品牌时刻（如 Tab 选中、会员皇冠）。

## 新增公共组件

基础组件（`components/base`，`ui-` 前缀，全局注册，不含业务）：

| 组件 | 用途 | 替代的手写代码 |
|---|---|---|
| `ui-tag` | 小标签：tone = primary / accent / coin / vip / free / hot / finished / locked / neutral；variant = soft / solid / glass | 各页 badge、tag |
| `ui-chip` | 可选胶囊（筛选、搜索历史），`active` 选中 | 剧场分类、搜索历史 |
| `ui-section-header` | 区块标题 + 说明 + 右侧操作（插槽或 actionText） | 各页 section 标题 |
| `ui-avatar` | 头像，缺省显示图标，可带品牌渐变光环 | 我的、编辑资料 |
| `ui-action-bar` | 底部固定操作栏（玻璃、安全区、占位） | 充值、会员、详情、资料、帮助底栏 |
| `ui-state` | 加载 / 错误 / 空 三态切换，状态为 ready 时显示插槽 | 各页 loading→error→empty 分支 |
| `ui-skeleton` | 骨架屏：rows / card 两种形态，带柔光扫过动画 | 首屏 spinner |
| `ui-search-bar` | 搜索框；readonly 时整块可点（用于跳转搜索页） | 剧场、搜索页 |
| `ui-notes` | 说明条目列表 | 充值、会员页说明 |
| `ui-rank-badge` | 名次数字（前三名渐变） | 搜索热榜、排行 |
| `ui-cell` 扩展 | 增加 `desc`（第二行说明）、`iconTone`（图标底色）、右侧插槽 | 流水行、帮助问答 |

业务基础组件（`components/biz`）：

| 组件 | 用途 |
|---|---|
| `price-option` | 可选价格卡（会员套餐、充值档位）：名称、价格、副价、角标、选中态 |
| `asset-card` | 资产卡：coin（泡泡余额）/ vip（会员状态）两种主题，可带操作 |
| `drama-hero` | 模糊封面头图：背景、遮罩、封面、标题、标签、插槽 |
| `follow-button` | 追剧按钮：图标 + 文案，选中时心形弹跳；immersive 用于推荐页 |

## 交互动效（灵动）

- 可点的卡片和按钮：按下缩放到 0.97，150ms。
- 追剧心形：选中时弹性放大（`--ease-spring`）。
- 图片淡入，骨架屏柔光扫过；弹层自下而上滑入。
- 浮在内容上的栏（Tab 栏、底部操作栏、滚动后的导航栏）用玻璃：`rgba(255,255,255,.78)` + `backdrop-filter: blur(40rpx)`。

## 验收标准

- [ ] `tokens.scss`、`palette.ts`、`app.json` 原生颜色全部换成蜜桃樱，守卫测试通过
- [ ] 图标全部换成 Solar，`NOTICE` 写明来源和许可
- [ ] 上表新组件全部实现，并在 `packages/dev/components` 演示页可见
- [ ] 页面不再手写上表列出的重复 UI（检查 member、recharge、mine、theater、search、detail、txns、help、profile、follow）
- [ ] e2e 全部通过，截图逐页查看符合设计理念
