# server/AGENTS.md — Go 后端说明

技术栈：Go 1.27 · Gin 1.12 · Dgraph v25（客户端 dgo v250）· Redis（go-redis v9）· viper · zap · JWT。
选型原因见 `docs/adr/0001-tech-stack.md`。

## 目录结构（规划，按此创建）

```
server/
├── cmd/server/main.go        入口：只做 config.Load → app.New → app.Run
├── internal/
│   ├── app/                  组装根：连接 Dgraph/Redis、应用 schema、注册路由、启动 HTTP
│   ├── config/               配置加载：config.yaml + APP_ 环境变量覆盖
│   ├── httpx/                Gin 中间件、统一响应、错误到 HTTP 状态码的映射
│   ├── gen/openapi/          oapi-codegen 生成的接口代码（不要手改）
│   ├── platform/             与业务无关的基础设施
│   │   ├── dgraph/           Dgraph 客户端封装、事务与重试、schema 步骤执行器、测试用假引擎
│   │   ├── redisx/           Redis 客户端、分布式锁、限流
│   │   └── wechat/           登录 code2session、access_token、媒资管理、虚拟支付、订阅消息、播放器解锁数据加密
│   └── module/               业务模块，每个模块一个目录
│       ├── health/           存活与就绪检查
│       ├── auth/             小程序登录、JWT 签发与刷新
│       ├── user/             用户资料
│       ├── drama/            剧目与剧集（从媒资同步）
│       ├── unlock/           解锁判断、解锁记录
│       ├── wallet/           泡泡余额与流水
│       ├── order/            充值与购买订单、虚拟支付回调
│       ├── member/           会员（含 iOS 订阅）
│       ├── follow/           追剧、观看历史
│       └── feed/             推荐流、排行榜
├── configs/config.example.yaml   配置模板（只放占位值）
└── archtest/                 结构测试：文件行数上限、模块依赖方向
```

## 每个业务模块的固定文件

| 文件 | 职责 | 允许依赖 |
|---|---|---|
| `handler.go` | 只处理 HTTP：绑定参数、调用 service、返回统一响应 | 本模块 service、`httpx` |
| `service.go` | 业务规则 | 本模块 data、其他模块的 **service 接口** |
| `data.go` | 读写 Dgraph / Redis，DQL 只能写在这里 | `platform/*` |
| `schema.go` | 本模块的 Dgraph schema 步骤 | `platform/dgraph` |
| `model.go` | 本模块的数据结构 | 无 |
| `*_test.go` | 与被测文件放在一起 | — |

文件变大时按主题拆分，例如 `service_unlock.go`、`data_ledger.go`，单文件不超过 600 行。

## 规则

- **依赖方向**：`handler → service → data → platform`。`platform` 不能引用 `module`；模块之间不能直接调用对方的 `data`。由 `archtest/` 里的测试强制检查。
- **Dgraph**
  - 多项目共用 Dgraph 时，本项目只使用独立的 namespace 和账号（见 `docs/adr/0003-shared-dev-infra.md`）。**禁止**使用 groot 账号、禁止 `DropAll` 等全局操作、禁止跨 namespace 访问。
  - DQL 字符串只出现在各模块的 `data*.go` 里，不要散落到别处。
  - schema 只能通过 `schema.go` 的步骤变更，在启动时按顺序、幂等地执行；处理请求的代码里禁止改 schema。
  - 写操作需要保证一致性时用 upsert 块或显式事务；遇到事务冲突用 `platform/dgraph` 提供的有限次重试。
- **Redis**：使用配置里指定的独立 DB 编号；key 统一格式 `dj:<模块>:<用途>:<id>`；除非明确需要永久保存，否则必须设置过期时间；禁止 `FLUSHDB`、`FLUSHALL`、`KEYS *` 这类会影响整个库或阻塞服务的命令。
- **钱**：金额和泡泡一律用 `int64`，单位"分"或"个"。钱包采用"只追加的流水 + 余额"模型，每次扣费都带幂等键（订单号或解锁请求号），重复请求不能重复扣费。
- **统一响应**：`{"code": 0, "message": "ok", "data": ...}`，`code=0` 表示成功；错误用 `httpx` 里预定义的错误类型，不要把内部错误信息直接返回给客户端。
- **密钥**：AppSecret、虚拟支付 AppKey、JWT 密钥只从配置读取；发布模式下如果还是默认值，拒绝启动。
- **测试**：每个模块的数据层有 Dgraph/Redis 实现（`data.go`）和内存实现（`data_memory.go`），单元测试和 `app.store=memory` 都用内存实现；需要真实 Dgraph/Redis 的测试加 `//go:build integration`。
- **登录**：接口默认需要令牌；契约里写 `security: []` 的接口才公开（`internal/app/router.go` 从内嵌契约读取，不要另写白名单）。

## 常用命令

```bash
cp configs/config.example.yaml config.yaml   # 首次：复制配置模板后填写
go run ./cmd/server                 # 本地启动，默认监听 :8088，健康检查 GET /api/v1/healthz
APP_APP_STORE=memory go run ./cmd/server   # 没有 Dgraph/Redis 时：数据存内存（重启丢失），自动导入 seed/dramas.json 示例剧目，配合登录桩做本地调试和自动化截图
go run ./cmd/seed                   # Dgraph 模式下导入示例剧目（发布模式禁止）
../scripts/gen-sample-media.sh      # 用 ffmpeg 生成推荐页示例片段到 data/files/samples/（可选，生成后重启或重新 seed）
go test ./...                       # 单元测试
go test -tags=integration ./...     # 集成测试
```
