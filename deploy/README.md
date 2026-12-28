# deploy — 部署编排

| 文件 | 用途 |
|---|---|
| `docker-compose.demo.yml` | 本地免装 Go 体验版：仅启动内存模式后端（自带 16 部示例剧含《改命代码》+ 开发桩，占内存 < 50MB） |
| `docker-compose.yml` | 本地开发数据库：只起 Dgraph + Redis（端口仅绑 `127.0.0.1`），后端在宿主机 `go run` |
| `docker-compose.prod.yml` | 生产全套（裸机推荐）：Dgraph + Redis + 后端 + Caddy 自动 HTTPS，支持源码 `--build` 或直拉 GHCR 预构建镜像 |
| `docker-compose.no-caddy.yml` | 生产覆盖文件（宝塔 / 1Panel / 已有 Nginx）：关闭内置 Caddy，后端仅映射 `127.0.0.1:8088`，零 80/443 端口冲突 |
| `Caddyfile` | Caddy 配置：自动申请、续期 HTTPS 证书并反向代理到后端 |
| `nginx-proxy.example.conf` | 宝塔面板 / 1Panel / 原生 Nginx 反向代理参考配置 |
| `.env.example` | 生产环境变量模板（推荐直接运行 `bash scripts/deploy-init.sh` 自动生成 `deploy/.env`，`.env` 绝不提交） |
| `data/` | 持久化运行数据（已在 `.gitignore` 中，不提交） |

完整步骤、2G/4G 选型、备份与排障见 [docs/runbooks/deploy.md](../docs/runbooks/deploy.md)。

## 线上 Dgraph 参数的原因

生产环境关键加固与调优要点：

- **端口不对外**：Dgraph、Redis 只在 Compose 内部网络里；白名单收敛到内部网段 `172.30.0.0/16`。
- **`--limit "disallow-drop=true"`**：把「线上禁止清库」从约定变成数据库层面的硬约束，单个属性 / 类型的删除不受影响。
- **内存上限 + `GOMEMLIMIT` 一起设**：只设上限时 Go 运行时不知道天花板，Alpha 会被 OOM 反复杀掉；`GOMEMLIMIT` 约取上限的一半，给非堆内存留余量。
- 后端只信任来自内部网段（或本机反代 `127.0.0.1/32`）的 `X-Forwarded-For`（`APP_APP_TRUSTED_PROXIES`），确保虚拟支付接口拿到用户真实 IP。

如需与其他项目共用数据库实例，隔离规范见 [ADR 0003](../docs/adr/0003-shared-dev-infra.md)。
