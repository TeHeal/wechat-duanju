---
name: deploy-wechat-duanju
description: 引导并协助用户完成 wechat-duanju（开源微信短剧小程序：原生微信小程序 + Go 后端）的本地零依赖预览、Linux 服务器生产部署（支持内置 Caddy 自动 HTTPS 与宝塔/1Panel/Nginx 反代）、小程序端改配及提审前自检。当用户说「帮我部署这个短剧小程序」「跑起来看看效果」「换成我的 AppID 上线」时使用本技能。
---

# wechat-duanju 智能体一键部署与上线指南

本技能供 Claude Code、Antigravity、Cursor、Codex 等 AI 编码助手使用，用于一步步带领用户把 `wechat-duanju` 从本地跑通到正式上线。

## 硬性安全边界（必须遵守）

- **绝不把真实密钥提交到 Git 或打印在公开日志中**：`WECHAT_APP_SECRET`、`PAY_APP_KEY`、`JWT_SECRET`、`REDIS_PASSWORD` 只能写入本地 `server/config.yaml` 或服务器 `deploy/.env`（均已在 `.gitignore` 中）。
- **以下操作必须停下来请用户亲自完成**：
  1. 在微信开发者工具扫码登录；
  2. 在微信公众平台配置合法域名、添加短剧播放器插件、开通虚拟支付、上传会员道具、购买媒资流量包；
  3. 填写或保管任何真实密钥；
  4. 点击微信开发者工具「上传」并在公众平台提交审核与发布。

---

## 第一步：先问用户目标场景（只问 1 个问题）

先向用户确认他们现在想做哪一档，不要把所有步骤一股脑抛出来：

1. **本地看效果（1 分钟，无需服务器与微信账号）** → 执行「路径 A」
2. **部署到自己的 Linux 服务器并对接自己的微信小程序** → 执行「路径 B + 路径 C」
3. **只改小程序端配置准备上传体验版 / 正式版** → 直接执行「路径 C」

---

## 路径 A：本地零依赖快速预览（后端 + 小程序模拟器）

提醒用户：**微信小程序分为后端服务与小程序前端两部分**，启动本地后端后，需要在微信开发者工具中导入 `miniprogram/` 才能看到界面。

1. 检查本机已有环境（优先用已安装的工具，不强迫多装）：
   - **有 Go 1.27+**：
     ```bash
     cd server
     cp configs/config.example.yaml config.yaml
     APP_APP_STORE=memory go run ./cmd/server
     ```
   - **没装 Go 但有 Docker**：
     ```bash
     docker compose -f deploy/docker-compose.demo.yml up -d
     # 如无法直拉 GHCR 镜像，改用本地构建：
     docker compose -f deploy/docker-compose.demo.yml up -d --build
     ```
2. 验证后端存活：请求 `GET http://127.0.0.1:8088/api/v1/healthz`，确认返回 `code: 0`。
3. 引导用户打开**微信开发者工具** → 导入 `miniprogram/` 目录（默认已设测试号 `touristappid`，开发版直连 `http://127.0.0.1:8088`）→ 如提示域名校验失败，在开发者工具「详情 → 本地设置」勾选「不校验合法域名」。
4. 此时用户即可体验推荐流、剧场（含 16 部示例剧，首推《改命代码》）、详情选集、泡泡充值（开发桩直接到账）、会员与追剧。

---

## 路径 B：生产服务器 Docker 部署（支持裸机与宝塔 / 1Panel）

在操作服务器前，先向用户确认 4 件事（缺哪项就问哪项）：
- 是否有**中国大陆服务器**（2C2G 体验起步，正式推荐 2C4G）以及一个**已 ICP 备案并解析到该服务器**的域名？
- 服务器上是否**已经安装了宝塔面板 / 1Panel / Nginx** 占用 80/443 端口？
- 目前是先上**体验测试版**（未开通虚拟支付，`APP_MODE=debug` 走开发桩），还是已拿到现网虚拟支付 `offerId` + `AppKey` 准备**正式上线**（`APP_MODE=release`）？
- 用户的微信小程序 `AppID`（密钥请指导用户自行在服务器 `.env` 中填入，不要粘贴进聊天记录）。

### 推荐执行步骤

1. **检查基础环境与内存**：
   - 确认已安装 `docker` 与 `docker compose`。
   - 检查内存（`free -m`）：若为 **2G 小内存服务器**，提醒用户先开 2G swap，并在 `.env` 中使用 2G 省内存参数（`DGRAPH_MEMORY=1G`、`DGRAPH_GOMEMLIMIT=600MiB`、`DGRAPH_CACHE_MB=64`、`ZERO_MEMORY=256M`、`REDIS_MAXMEMORY=64mb`）。
2. **运行一键初始化脚本（最省心）**：
   ```bash
   bash scripts/deploy-init.sh
   ```
   脚本会自动生成强随机 `JWT_SECRET` / `REDIS_PASSWORD`、识别 2G/4G 内存并写入 `deploy/.env`（权限 `600`）、创建 `deploy/data/prod/files` 并设置 `uid 10001` 属主。
3. **按反代模式启动服务**：
   - **裸机（80/443 空闲，使用内置 Caddy 自动申请 HTTPS 证书）**：
     ```bash
     cd deploy
     # 源码构建启动：
     docker compose -f docker-compose.prod.yml --env-file .env up -d --build
     # 或直拉 GHCR 预构建镜像（需在 .env 设置 SERVER_IMAGE=ghcr.io/teheal/wechat-duanju-server:latest）：
     docker compose -f docker-compose.prod.yml --env-file .env up -d --pull always --no-build
     ```
   - **已有宝塔 / 1Panel / Nginx（避免 80/443 端口冲突）**：
     ```bash
     cd deploy
     docker compose -f docker-compose.prod.yml -f docker-compose.no-caddy.yml --env-file .env up -d --build
     ```
     然后引导用户参照 `deploy/nginx-proxy.example.conf`，在宝塔 / 1Panel / Nginx 中配置 HTTPS 并将站点反向代理到 `http://127.0.0.1:8088`。
4. **验收后端**：
   - 查看日志：`docker compose -f deploy/docker-compose.prod.yml logs --tail=50 server`
   - 验证接口：`curl -fs https://<你的域名>/api/v1/healthz` 必须返回正常 JSON。

---

## 路径 C：小程序端配置与微信公众平台上线

1. **运行一键改配脚本**（修改 `miniprogram/project.config.json`、`miniprogram/src/config/env.ts`、`miniprogram/src/config/app-info.ts`）：
   ```bash
   bash scripts/configure-mp.sh
   ```
2. **运行工程与上线自检**：
   ```bash
   bash scripts/verify.sh
   bash scripts/release-check.sh
   ```
3. **对照清单提醒用户完成微信公众平台配置**（详见 `docs/wechat/account-status.md` 与 `docs/runbooks/release-checklist.md`）：
   - 服务类目：`文娱 > 微短剧`
   - 插件管理：添加官方短剧播放器插件 `wx94a6522b1d640c3b`
   - 服务器域名：将 `https://<你的域名>` 加入 `request` 和 `downloadFile` 合法域名
   - 媒资管理：上传审核剧目并购买「短剧播放器定向流量」资源包
   - 虚拟支付：开通后记下 `offerId` 与现网 `AppKey`，设置代币兑换比例（默认 `1 元 = 100 泡泡`），上传 4 个会员道具（`vip_7d` / `vip_30d` / `vip_90d` / `vip_365d`，价格必须与 `server/internal/module/member/model.go` 一致）
   - 隐私保护指引：按 `miniprogram/src/packages/about/doc/content.ts` 填写（头像昵称、相册仅写入）
4. 请用户在微信开发者工具中编译确认无误后点击「上传」，在公众平台设为体验版做真机全路径验收，通过后提交审核发布。

---

## 常见故障速查

| 现象 | 原因与处理 |
|---|---|
| 启动时报错 `bind: address already in use`（80/443） | 服务器已有宝塔/Nginx，改用 `-f docker-compose.prod.yml -f docker-compose.no-caddy.yml` 组合启动 |
| 上传头像 / 同步封面报 `permission denied` | 宿主机目录属主未设为 10001：执行 `sudo chown -R 10001:10001 deploy/data/prod/files` |
| 2G 服务器 Dgraph 频繁重启（OOM） | 检查 `.env` 中 `DGRAPH_CACHE_MB=64`、`DGRAPH_GOMEMLIMIT=600MiB`，并确认已开启 2G swap |
| 真机播放器付费集一直转圈或报 `21003` | 解锁数据解密密钥取法不匹配：把 `.env` 中 `WECHAT_LOCK_KEY` 在 `string` 和 `decoded` 间切换后重启 `server` |
| 播放器停在封面不播（日志 `10090016`） | 微信公众平台「短剧播放器定向流量」未购买或余量为 0 |
| 虚拟支付充值报 `-15011` / 会员报 `-15013` | `-15011` 为沙箱/现网环境不匹配（正式版需 `PAY_ENV=0` + 现网 AppKey）；`-15013` 为道具价格与后端常量不一致 |
