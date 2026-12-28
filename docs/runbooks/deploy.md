# 完整部署上线手册

一套命令跑起生产全栈（Dgraph + Redis + Go 后端 + HTTPS 反代），支持**裸机自动 HTTPS** 与 **宝塔 / 1Panel / 已有 Nginx 零冲突接入**两种模式。所有编排文件位于 `deploy/`。

> **习惯用 AI 助手部署？** 直接把仓库交给 Claude Code / Antigravity / Cursor / Codex，发送：
> `请阅读 skills/deploy-wechat-duanju/SKILL.md，一步步引导并帮我完成服务器部署和小程序配置。`

---

## 一、服务器选型与前置准备

| 规格 | 适用场景 | 内存建议 |
|---|---|---|
| **2 核 2G** | 体验版验证、低并发尝鲜 | 选 `scripts/deploy-init.sh` 的 `2g` 档位，**务必额外加 2G swap** |
| **2 核 4G**（推荐） | 正式上线、稳定运营 | 选 `4g` 标准档位，Dgraph 与 Redis 游刃有余 |

上线前准备：
- **中国大陆服务器**（微信小程序只能请求已 ICP 备案的 HTTPS 域名），已安装 Docker 与 Docker Compose 插件。
- 一个**已备案**域名，解析到该服务器 IP。
- 微信公众平台准备（完整自检表见 [docs/wechat/account-status.md](../wechat/account-status.md)）：
  - 服务类目 `文娱 > 微短剧` 已通过；
  - 已添加官方短剧播放器插件 `wx94a6522b1d640c3b`；
  - 「开发管理 → 开发设置 → 服务器域名」将 `https://你的域名` 加入 `request` 与 `downloadFile` 合法域名；
  - 虚拟支付未开通前可先用 `APP_MODE=debug` 上体验版测试；正式上线需现网 `offerId`、`AppKey` 并发布会员道具。

---

## 二、后端一键部署（约 5 分钟）

### 1. 克隆仓库并运行一键初始化脚本

```bash
git clone https://github.com/TeHeal/wechat-duanju.git
cd wechat-duanju
bash scripts/deploy-init.sh
```

脚本会自动完成：
- 检测物理内存并推荐 `2g` / `4g` 内存调优参数；
- 自动生成 32 位强随机 `JWT_SECRET` 与 `REDIS_PASSWORD`；
- 交互录入域名、AppID、AppSecret、运行模式与反代方式，生成权限为 `600` 的 `deploy/.env`；
- 自动创建 `deploy/data/prod/files` 并设置后端容器所需的 `uid 10001` 属主（非 root 运行时请按提示补跑一条 `sudo chown -R 10001:10001 deploy/data/prod/files`）。

> **2G 小内存服务器请先添加 2G swap**：
> ```bash
> sudo fallocate -l 2G /swapfile && sudo chmod 600 /swapfile && sudo mkswap /swapfile && sudo swapon /swapfile
> echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
> ```

### 2. 按服务器情况启动服务（二选一）

#### 模式 A：裸机服务器（推荐，内置 Caddy 自动申请 HTTPS 证书）

前提：放行防火墙 / 安全组的 `80` 和 `443` 端口。

```bash
cd deploy
# 方式 1：本地源码构建启动（deploy-init.sh 已默认配置国内 GOPROXY 与阿里云 APK 源）
docker compose -f docker-compose.prod.yml --env-file .env up -d --build

# 方式 2：直接拉取 GHCR 预构建镜像（省去服务器编译 Go，2G 机器极速启动）
# 确认 .env 中 SERVER_IMAGE=ghcr.io/teheal/wechat-duanju-server:latest
docker compose -f docker-compose.prod.yml --env-file .env up -d --pull always --no-build
```

#### 模式 B：已有宝塔面板 / 1Panel / Nginx（零 80/443 端口冲突）

```bash
cd deploy
docker compose -f docker-compose.prod.yml -f docker-compose.no-caddy.yml --env-file .env up -d --build
```

此时内置 Caddy 不会启动，后端安全监听在 `127.0.0.1:8088`。
随后在宝塔 / 1Panel 面板新建站点（填你的已备案域名并一键申请 Let's Encrypt HTTPS 证书），参考 [deploy/nginx-proxy.example.conf](../../deploy/nginx-proxy.example.conf) 添加反向代理指向 `http://127.0.0.1:8088` 即可。

### 3. 验证后端就绪

```bash
docker compose -f deploy/docker-compose.prod.yml logs --tail=50 server
curl -fs https://你的域名/api/v1/healthz
```

看到 `{"code":0,"message":"ok",...}` 即部署成功！后端启动时自动迁移 Dgraph schema，配置了 `WECHAT_APP_SECRET` 后会自动定时同步微信「媒资管理」中的剧目。

---

## 三、小程序端一键配置与上传

回到本地开发机（安装有 Node.js 与微信开发者工具）：

```bash
bash scripts/configure-mp.sh    # 交互式一键修改 AppID、后端域名、小程序名称与运营主体
bash scripts/release-check.sh   # 上线前配置自检
```

随后打开**微信开发者工具**导入 `miniprogram/` 目录，编译验证无误后点击「上传」，在微信公众平台设为体验版做真机验收（完整验收清单见 [docs/runbooks/release-checklist.md](release-checklist.md)），通过后提交审核。

---

## 四、日常更新、测试环境与备份

### 更新服务端

```bash
cd wechat-duanju && git pull
cd deploy && VERSION=$(git rev-parse --short HEAD) docker compose -f docker-compose.prod.yml --env-file .env up -d --build server
```

### 数据目录与备份

- 持久化数据全在 `deploy/data/prod/`：`alpha`、`zero`（Dgraph）、`redis`、`files`（头像、封面）、`caddy`（证书）。
- Dgraph 已启用 `--limit "disallow-drop=true"`，从数据库层防止误清库。
- 定时备份：每天通过 Dgraph Admin 接口导出 RDF 并打包 `deploy/data/prod/files/` 拷至异地存储；**务必确认导出文件非空后再轮转清理旧备份**。

### 同机再起一套测试环境

复制 `deploy/` 为 `deploy-test/`，在 `.env` 中换子域名（如 `api-test.example.com`）与沙箱 `PAY_ENV=1` / 沙箱 `AppKey`，并将 Compose `name:` 改为 `duanju-test`、采用 `docker-compose.no-caddy.yml` 与不同 `SERVER_PORT`（如 `8089`）由统一反代转发。

---

## 五、常见问题排障

| 现象 | 原因与处理 |
|---|---|
| 启动报错 `bind: address already in use`（80/443） | 服务器已有宝塔 / 1Panel / Nginx，请使用模式 B（`-f docker-compose.prod.yml -f docker-compose.no-caddy.yml`） |
| 头像上传或媒资封面同步报 `permission denied` | 后端容器以 `uid 10001` 运行，执行 `sudo chown -R 10001:10001 deploy/data/prod/files` |
| 2G 小机器 Alpha 反复重启 / OOM | 核对 `.env` 使用 `2g` 档位（`DGRAPH_CACHE_MB=64`、`DGRAPH_GOMEMLIMIT=600MiB`）并确认 2G swap 已开启 |
| 小程序请求提示不在合法域名列表 | 在微信公众平台将后端 HTTPS 域名加入 `request` 和 `downloadFile` 合法域名 |
| 播放器付费集一直转圈或报 `21003` | 解锁数据解密密钥取法不匹配：`.env` 中 `WECHAT_LOCK_KEY` 在 `string` 和 `decoded` 间切换后重启 `server` |
| 播放器停在封面不播放（`10090016`） | 公众平台「短剧播放器定向流量」资源包余额为 0，续费后立即恢复 |
| 充值报 `-15011` / 会员报 `-15013` | `-15011` 为沙箱/现网参数混用（正式版必须 `PAY_ENV=0` + 现网 AppKey）；`-15013` 为公众平台道具价格与 `server/internal/module/member/model.go` 不一致 |
| Caddy 证书申请失败 | 检查域名 DNS 是否解析到本机、安全组与防火墙是否放行 `80/443` |
