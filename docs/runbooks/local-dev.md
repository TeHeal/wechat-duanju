# 本地开发环境

## 需要安装

| 工具 | 用途 | 说明 |
|---|---|---|
| Go 1.27+ | 后端编译与测试 | 运行 `server/` |
| Node.js LTS | 小程序类型检查、代码检查、自动化测试 | 运行 `miniprogram/` |
| 微信开发者工具（稳定版） | 编译、模拟器、真机预览、上传 | 导入 `miniprogram/` |
| Docker / Docker Compose | 本地启动 Dgraph + Redis（可选） | 只跑内存演示模式时不需要 |
| Git（Windows 含 Git Bash） | 代码管理与运行 `scripts/*.sh` | Windows 下用 Git Bash 执行脚本 |

## 两种本地后端启动方式

### 1. 内存模式（零依赖，1 分钟看效果）

不需要安装 Docker 或配置微信账号：

```bash
cd server
cp configs/config.example.yaml config.yaml
APP_APP_STORE=memory go run ./cmd/server
```

启动后自动导入 `server/seed/dramas.json` 中的 16 部示例剧，登录和支付走开发桩，足够调界面和跑 e2e。

### 2. 真实数据库模式（Dgraph + Redis）

```bash
docker compose -f deploy/docker-compose.yml up -d
cd server
go run ./cmd/seed
go run ./cmd/server
```

> 如需与团队其他服务共用已有的 Dgraph / Redis，请严格遵循 [ADR 0003](../adr/0003-shared-dev-infra.md) 使用独立的 namespace、账号和 Redis DB。

## 集成测试

接口流程测试（`server/internal/app/*_test.go`）默认跑在内存实现上；加 `-tags=integration` 换成真实 Dgraph + Redis：

```bash
cd server
APP_DGRAPH_ADDR=127.0.0.1:9080 APP_REDIS_ADDR=127.0.0.1:6379 APP_REDIS_DB=1 go test -tags=integration -count=1 ./internal/app/
```

CI 每次提交都会用 `deploy/docker-compose.yml` 起真实数据库跑一遍集成测试。

## 微信开发者工具首次设置

1. 打开微信开发者工具并扫码登录。
2. 如需运行自动化截图（`npm run e2e`），在「设置 → 安全设置」打开**服务端口**。
3. 导入项目时选择 `miniprogram/` 目录；本地看效果可先用测试号，接入官方播放器和真机预览时换成你自己的小程序 AppID。

## 本地配置

- 后端：复制 `server/configs/config.example.yaml` 为 `server/config.yaml`，填入本地值（该文件已在 `.gitignore` 中，绝不提交）。
- 密钥（AppSecret、虚拟支付 AppKey、JWT 密钥）只放在本地配置或环境变量里。

## 真机预览

手机上跑开发版、连本机后端：`scripts/preview.sh`。前提和步骤（局域网地址启动后端、防火墙、手机打开调试）见 [docs/runbooks/release-checklist.md](release-checklist.md) 第 1 节。
