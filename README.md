<p align="center">
  <img src="docs/assets/banner.png" alt="微信短剧小程序 wechat-duanju" width="100%" />
</p>

<p align="center">
  <a href="https://github.com/TeHeal/wechat-duanju/actions/workflows/verify.yml"><img src="https://img.shields.io/github/actions/workflow/status/TeHeal/wechat-duanju/verify.yml?branch=main&style=flat-square&label=CI" alt="CI" /></a>
  <img src="https://img.shields.io/badge/License-Apache--2.0%20%E5%8F%AF%E5%95%86%E7%94%A8-ff5c8a?style=flat-square" alt="License" />
  <img src="https://img.shields.io/badge/WeChat-MiniProgram%20TS%2FSass-a77bff?style=flat-square" alt="WeChat MiniProgram" />
  <img src="https://img.shields.io/badge/Backend-Go%201.27%20%2B%20Gin-38bdf8?style=flat-square" alt="Go Backend" />
  <img src="https://img.shields.io/badge/Database-Dgraph%20v25%20%2B%20Redis-2bb673?style=flat-square" alt="Dgraph & Redis" />
  <img src="https://img.shields.io/badge/AI--Native-Agent%20Skills-f5a524?style=flat-square" alt="Agent Skills" />
</p>

# 微信短剧小程序（wechat-duanju）

一套开箱即用、合规可上线的开源微信短剧小程序全套方案（**Apache-2.0，允许免费商用**）：**原生微信小程序（TypeScript + Sass） + Go 1.27 后端**。
完整打通微信**官方短剧播放器插件**、**媒资管理自动同步**与**微信虚拟支付（安卓 / iOS 统一接口）**，采用全新「蜜桃樱」年轻化设计语言，提供从 1 分钟体验、5 分钟 Docker 上线到 AI 智能体一键代部署的完整链路。

---

## 按你的场景，选择最合适的上手方式

| 使用场景 | 推荐方式 | 直达入口 |
|---|---|---|
| **自主部署与二次开发**（研发团队 / 个人开发者） | **Docker 自助部署**：一键脚本（支持裸机 Caddy 自动 HTTPS & 宝塔 / 1Panel 反代）+ 小程序一键改配 | [→ 快速开始与部署](#快速开始与部署) |
| **AI 助手协同部署与定制**（AI 漫剧团队 / 习惯 AI 协作） | **Agent Skills 引导**：内置通用 `SKILL.md`，发一句话让 AI 协助完成服务器与小程序配置 | [→ 用 AI 助手协助部署](#用-ai-助手一步步帮你部署推荐) |
| **聚焦内容与业务，希望快速省心上线**（剧方 / MCN / 企业） | **一站式交付与定制**：把部署、微信接入、提审与定制交给熟悉这套架构的团队快速落地 | [→ 商业支持与一站式上线服务](#商业支持与一站式上线服务) |
| **参与开源共建 / 查阅微信实战经验**（贡献者 / 架构师） | **透明共建 & 避坑文档**：查阅官方播放器加密解锁、虚拟支付与媒资同步笔记，欢迎提 PR | [→ 微信能力要点](docs/wechat/README.md) · [参与贡献](CONTRIBUTING.md) |

---

## 成品与界面预览

> **线上真实体验**：基于本开源方案构建的正式版小程序正在微信审核中，过审后将第一时间在此放置官方小程序码，微信扫码即可直接真机体验。

<p align="center">
  <img src="docs/assets/showcase.png" alt="小程序核心页面预览（示例剧《改命代码》）" width="100%" />
</p>

| 推荐（沉浸刷剧） | 剧场（蜜桃樱） | 详情与选集 | 泡泡解锁面板 | 追剧会员 |
|---|---|---|---|---|
| 上下滑动看片段，一键「看全集」 | 轮播、分类、排行、搜索 | 免费集标识、继续看第 N 集、追剧 | 单集泡泡解锁 / 去充值 / 开通会员 | 周卡到年卡，续费自动顺延 |

## 核心功能

- **官方合规播放**：接入微信官方短剧播放器插件（`wx94a6522b1d640c3b`），符合微信「短剧合作推广计划」接入要求；解锁状态由后端加密下发，前端不做权限判断。
- **完整商业变现**：泡泡充值（虚拟支付代币模式，余额由微信托管）、单集解锁（只追加流水 + 幂等扣费）、会员单次购买（道具直购，续费顺延）；金额全用整数「分」，安卓与 iOS 共用同一套接口。
- **内容与媒资同步**：后端自动定时从微信「媒资管理」增量同步剧目与封面；提供推荐流、剧场轮播、分类筛选、热度排行与关键词搜索。
- **追剧与个人中心**：`wx.login` 静默登录、头像昵称修改、追剧与观看进度同步、「有更新」提醒、泡泡收支明细。
- **年轻化视觉与合规**：遵循「柔美 · 灵动 · 通透」设计理念（[docs/product/design.md](docs/product/design.md)），全站 CSS 设计变量（一处换肤）+ Solar 圆润线性图标；内置用户协议、隐私政策、未成年人保护说明、客服与帮助页。

## 系统架构

```mermaid
flowchart LR
    MP["原生微信小程序<br/>TypeScript + Sass + 官方短剧播放器"]
    SPEC["api/openapi.yaml<br/>唯一接口契约 · 双端代码生成"]
    API["Go 1.27 + Gin 后端<br/>JWT 鉴权 · 加密解锁 · 幂等钱包 · 媒资同步"]
    DG["Dgraph v25<br/>剧目 / 用户 / 流水"]
    RD["Redis<br/>会话 / 缓存 / 限流"]
    WX["微信平台<br/>媒资管理 / 虚拟支付"]
    PROXY["Caddy 自动 HTTPS<br/>或 宝塔 / 1Panel / Nginx"]

    SPEC -. "gen-api.sh" .-> MP
    SPEC -. "gen-api.sh" .-> API
    MP -- "HTTPS / JSON" --> PROXY
    PROXY --> API
    API --> DG
    API --> RD
    API <--> WX
```

---

## 用 AI 助手一步步帮你部署（推荐）

本仓库内置了遵循通用规范的 **Agent Skills**，兼容 **Claude Code / Antigravity / Cursor / Codex**：

- 部署与上线技能：[skills/deploy-wechat-duanju/SKILL.md](skills/deploy-wechat-duanju/SKILL.md)
- 换肤与二开技能：[skills/customize-wechat-duanju/SKILL.md](skills/customize-wechat-duanju/SKILL.md)

克隆仓库后，直接把下面这句话发给你的 AI 助手即可：

```text
请阅读 skills/deploy-wechat-duanju/SKILL.md，一步步引导并帮我完成本地体验或服务器生产部署，以及小程序端配置。
```

---

## 快速开始与部署

> 微信小程序包含**后端服务（`server/`）**与**小程序前端（`miniprogram/`）**两部分。Windows 请使用 Git Bash 运行 `scripts/` 下的脚本。

### 1. 本地 1 分钟看完整交互（免数据库、免微信账号）

**方式一（已装 Go 1.27+）**：
```bash
cd server
cp configs/config.example.yaml config.yaml
APP_APP_STORE=memory go run ./cmd/server     # 内存模式：自带 16 部示例剧（首推《改命代码》）与开发桩
```

**方式二（没装 Go，仅装了 Docker）**：
```bash
docker compose -f deploy/docker-compose.demo.yml up -d
# 若无法直拉 GHCR 镜像，加上 --build 本地构建：
# docker compose -f deploy/docker-compose.demo.yml up -d --build
```

后端启动后，用[微信开发者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)导入 `miniprogram/` 目录（默认已设测试号 `touristappid`，直连 `http://127.0.0.1:8088`），即可完整体验推荐流、剧场、详情选集、泡泡充值（开发桩直接到账）、会员与追剧。

### 2. 生产服务器 5 分钟一键部署（裸机 Caddy / 宝塔 / 1Panel 全兼容）

详细图文说明、2G/4G 选型与排障见 **[docs/runbooks/deploy.md](docs/runbooks/deploy.md)**。核心只需 3 步：

```bash
# 第 1 步：交互式初始化（自动测 2G/4G 内存调参、自动生成随机密钥、建目录设权限）
bash scripts/deploy-init.sh

# 第 2 步（裸机推荐，自带 Caddy 自动申请 HTTPS 证书）：
cd deploy && docker compose -f docker-compose.prod.yml --env-file .env up -d --build
# 若服务器已有宝塔 / 1Panel / Nginx（避免 80/443 端口冲突），改用：
# cd deploy && docker compose -f docker-compose.prod.yml -f docker-compose.no-caddy.yml --env-file .env up -d --build
# 反代配置模板见 deploy/nginx-proxy.example.conf

# 第 3 步（本机一键修改小程序 AppID、后端域名、小程序名与运营主体）：
bash scripts/configure-mp.sh
```

> 2G 小机器不想现场编译 Go？在 `deploy/.env` 中设置 `SERVER_IMAGE=ghcr.io/teheal/wechat-duanju-server:latest`，启动时改用 `up -d --pull always --no-build` 即可直接拉取预构建镜像。

### 3. 微信公众平台必配清单

完整自检表见 [docs/wechat/account-status.md](docs/wechat/account-status.md)，上线前需在公众平台完成：
1. 服务类目添加 `文娱 > 微短剧` 并通过审核；
2. 「设置 → 第三方设置 → 插件管理」添加**官方短剧播放器**插件（`wx94a6522b1d640c3b`）；
3. 「开发管理 → 开发设置 → 服务器域名」将 `https://你的域名` 加入 `request` 与 `downloadFile` 合法域名；
4. 「媒资管理」上传剧目并购买「短剧播放器定向流量」资源包；
5. 开通**虚拟支付**：配置代币兑换比例（默认 1 元 = 100 泡泡），上传 4 个会员道具（`vip_7d` / `vip_30d` / `vip_90d` / `vip_365d`，价格须与 `server/internal/module/member/model.go` 一致）；
6. 「用户隐私保护指引」按 `miniprogram/src/packages/about/doc/content.ts` 如实填写。

---

## 商业支持与一站式上线服务

本仓库全部代码遵循 **Apache-2.0 永久开源免费**，绝不藏功能、不阉割。
如果你希望**把精力聚焦在剧目内容与业务增长上**，把服务器部署、HTTPS 配置、微信短剧接入与提审、或深度功能定制交给熟悉这套架构的团队快速落地，欢迎直接联系我们：

- **一站式交付上线**：协助服务器选型、生产环境 Docker 部署与调优、HTTPS 配置、微信短剧类目 / 播放器插件 / 媒资同步 / 虚拟支付 / 提审全流程陪跑上线。
- **品牌换皮与深度定制**：定制视觉主题、定制运营管理后台、对接激励视频广告变现、分销/CPS、或对接 AI 漫剧内容生产工作流。
- **长期运维与技术顾问**：微信平台新规跟进适配、大流量并发调优与线上故障响应。

**商务与部署咨询**：请发送邮件至 **`yikai@oheal.net`**（注明你的团队背景与项目需求，我们会尽快回复对接）。

---

## 目录结构与开发命令

| 目录 | 内容 |
|---|---|
| `miniprogram/` | 用户端微信小程序（原生 + TypeScript + Sass + Vitest 守卫测试） |
| `server/` | Go 1.27 + Gin 后端（分层架构 + `archtest` 依赖检查 + 集成测试） |
| `api/openapi.yaml` | 前后端唯一接口契约，Go 服务端骨架与小程序 TS 类型均由它生成 |
| `deploy/` | Docker Compose（演示 / 开发 / 生产 / 无 Caddy 宝塔反代）、Caddyfile、Nginx 模板 |
| `scripts/` | 一键验证、契约生成、生产初始化、小程序改配、真机预览、上线自检脚本 |
| `skills/` | 面向 AI 智能体的部署与安全二开技能（`SKILL.md`） |
| `docs/` | 产品目标、视觉规范、功能规格、ADR 架构决策、微信实战避坑文档、操作手册 |

```bash
scripts/verify.sh        # 全量守卫：无密钥检查 / 行数上限 / OpenAPI 契约 / Go fmt+vet+test / TS+lint+单测
scripts/gen-api.sh       # 修改 api/openapi.yaml 后重新生成 Go 与小程序 TS 代码
scripts/preview.sh       # 生成真机预览二维码（手机跑开发版，直连本机局域网后端）
scripts/release-check.sh # 上线前自检（完整提审流程见 docs/runbooks/release-checklist.md）
cd miniprogram && npm run e2e                           # 开发者工具自动化遍历截图
cd server && go test -tags=integration ./internal/app/  # 在真实 Dgraph/Redis 上跑接口集成测试
```

## Roadmap

- **v0.1（当前）**：官方短剧播放器、微信媒资定时同步、虚拟支付代币/会员道具、蜜桃樱视觉体系、Docker 生产编排（Caddy + 宝塔/1Panel 兼容）与 AI 智能体部署技能。
- **v0.2（规划中）**：**轻量单文件持久化模式（内置 SQLite，1 核 1G 机器零 Dgraph/Redis 单进程上线）**、Web 运营管理后台（`dashboard/`）、激励视频广告解锁单集、剧集更新订阅消息模板完善。

更多文档：[本地开发](docs/runbooks/local-dev.md) · [生产部署](docs/runbooks/deploy.md) · [微信能力实战要点](docs/wechat/README.md) · [目标与进度](docs/product/goal.md) · [参与贡献](CONTRIBUTING.md)

---

## 作者与支持方

- **作者**：一恺（[@TeHeal](https://github.com/TeHeal) · `yikai@oheal.net`）
- **支持方（Supported by）**：
  - 三时七渡（杭州）健康科技有限公司
  - 山东新视觉数码科技有限公司
  - 数视云创（北京）科技发展有限公司

## 许可证与版权

本项目基于 **Apache License 2.0** 开源（允许免费商用，保留 LICENSE 与 NOTICE 即可），详见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)。

Copyright © 2026 马一恺 (MaYiKai / [@TeHeal](https://github.com/TeHeal)).
