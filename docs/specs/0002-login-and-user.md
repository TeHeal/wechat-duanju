# 0002 登录与用户

- 状态：已确认（AI 自主决定，2026-12-26）
- 相关：0001 第 4 节（登录态）；微信文档 `wx.login`、`code2Session`、头像昵称填写能力

## 目标

用户打开小程序即自动登录（无登录页、无授权弹窗），后端拿到稳定的用户身份；用户可以主动设置头像和昵称。

## 用户流程

1. 小程序启动，或第一次调用需要登录的接口时：`wx.login` 拿 `code` → `POST /auth/login` → 得到我们自己的令牌（JWT）和用户资料。
2. 令牌存本地，有效期内冷启动直接用；过期或被后端拒绝（401）时静默重新登录，同一时间只登录一次。
3. 「我的」页点头像区域 → 资料页：点头像用微信「选择头像」，昵称输入框用 `type="nickname"`（微信自带昵称填写和安全检测）→ 保存。

## 接口（写进 api/openapi.yaml）

| 接口 | 说明 |
|---|---|
| `POST /auth/login` | 入参 `{ code }`；返回 `{ token, expiresIn, user }`。不需要令牌 |
| `GET /me` | 当前用户资料 |
| `PUT /me/profile` | 入参 `{ nickname?, avatarUrl? }`，返回更新后的资料 |
| `POST /me/avatar` | 上传头像（multipart，字段 `file`），返回 `{ url }` |

用户资料 `User`：`id`、`nickname`、`avatarUrl`、`createdAt`。不返回 openid。

## 数据

- Dgraph 类型 `User`：`user.id`（我们生成的 ID，`@index(exact) @upsert`）、`user.openid`（`@index(exact) @upsert`）、`user.unionid`（`@index(exact)`）、`user.nickname`、`user.avatar`、`user.created_at`、`user.last_login_at`。
- 同一个 openid 并发登录只能建一个用户：用 upsert 块按 openid 条件创建。
- Redis：`dj:auth:session_key:<userId>` 保存微信 session_key（播放器解锁数据加密要用），过期 3 天，每次登录刷新。
- 头像文件存服务器本地目录（配置 `storage.dir`），通过 `/files/` 对外提供；以后可换对象存储。

## 规则与边界情况

- 令牌：HS256，载荷只放用户 ID；有效期默认 72 小时（`jwt.ttl_hours`）。
- **开发模式桩**：`app.mode=debug` 且没配置 `wechat.app_secret` 时，不调用微信接口，所有 code 都映射到同一个开发用户 `dev_openid`，方便本地调试；发布模式启动时已强制要求配置 AppSecret。
- **内存存储**：`app.store=memory` 时用户数据和 session_key 存在进程内存里（重启丢失），只允许在 debug 模式使用，供没有 Dgraph/Redis 时本地调试和自动化截图；单元测试也用同一套内存实现。
- 昵称：去掉首尾空白后 1～20 个字；头像只接受本服务上传得到的地址。
- 头像上传：最大 2MB，只接受 JPEG / PNG / WebP（按文件内容判断，不信扩展名）。
- 微信接口失败（code 无效、频率限制）返回 401 / 503，不暴露微信原始错误。

## 验收标准

- [ ] 单元测试：同一 openid 多次登录得到同一用户；令牌签发/校验/过期；未带令牌访问 `/me` 返回 401；昵称校验；头像类型校验
- [ ] 小程序：冷启动自动登录；令牌失效后自动重登并重发请求；资料页能改头像昵称并在「我的」显示
- [ ] 自动化截图：「我的」页显示昵称和头像
