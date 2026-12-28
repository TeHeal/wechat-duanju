---
name: customize-wechat-duanju
description: 指导 AI 编码助手在不破坏架构守卫与 OpenAPI 契约的前提下，安全地对 wechat-duanju 进行品牌换肤、调整会员与泡泡定价、替换剧目数据或新增前后端业务功能。当用户说「帮我改主题色」「调整会员价格」「加一个新接口/页面」时使用本技能。
---

# wechat-duanju 智能体安全二开与定制指南

修改代码前，务必先阅读仓库根目录的 `AGENTS.md`（以及对应子目录的 `server/AGENTS.md` 或 `miniprogram/AGENTS.md`）。

## 四大高频定制场景

### 1. 品牌换肤与视觉调整
- **唯一色板来源**：`miniprogram/src/styles/tokens.scss`（设计理念见 `docs/product/design.md`）。
- **硬性约束**：禁止在页面或组件 `.scss` 里写死色值（`#xxx` / `rgb(...)`），只能引用 `var(--xxx)` 变量，否则 `miniprogram/tests/guards.test.ts` 守卫测试会直接失败。
- 图标更换：将 SVG 放入 `miniprogram/icons/` 后运行 `cd miniprogram && npm run gen:icons`，不要手改 `icons.gen.scss`。

### 2. 修改定价、免费集数与会员档位
- **硬性约束**：金额与泡泡一律使用整数（单位「分」或「个」），严禁使用浮点数；前端不做权限和价格决策。
- 对应修改位置（详见 `docs/product/pricing.md`）：
  - 新同步剧目的默认免费集数 / 单集泡泡价：`server/internal/app/media.go`（`mediaDefaultFree`、`mediaDefaultPrice`）
  - 泡泡充值档位：`server/internal/module/wallet/service.go`（`packYuan`）
  - 会员套餐与价格：`server/internal/module/member/model.go`（`Plans`）
- **重要提醒**：修改会员套餐 ID 或价格后，必须提醒用户同步修改微信公众平台「虚拟支付 → 道具管理」中的对应道具并重新发布，否则支付会报 `-15013`。

### 3. 新增或修改前后端接口（契约优先）
1. 先在 `docs/specs/` 补充或更新简短功能规格。
2. 修改唯一接口契约 `api/openapi.yaml`。
3. 运行 `bash scripts/gen-api.sh` 重新生成 Go 服务端骨架（`server/internal/gen/openapi/`）与小程序 TS 类型（`miniprogram/typings/api.gen.d.ts`）——**严禁手改任何带 `gen` 的文件**。
4. 按分层依赖方向 `handler → service → data → platform` 实现后端代码（`server/archtest/` 会强制检查模块边界）；同时维护 `data.go`（Dgraph/Redis）与 `data_memory.go`（内存存储与单测）。
5. 实现小程序页面或组件逻辑，单文件不超过 600 行。

### 4. 修改示例剧目与对接自有剧库
- 生产环境剧目由 `server/internal/module/drama/sync.go` 自动从微信「媒资管理」同步（间隔见 `wechat.media_sync_minutes`）。
- 本地演示示例剧目位于 `server/seed/dramas.json`（含首推示例剧《改命代码》）；如需生成推荐页示例短视频，运行 `bash scripts/gen-sample-media.sh`。

## 每次改动后的必跑验证

完成任何修改后，必须运行并全部通过：

```bash
bash scripts/verify.sh
```

涉及小程序界面变更时，若微信开发者工具已打开服务端口，运行 `cd miniprogram && npm run e2e` 截图检查页面视觉效果。
