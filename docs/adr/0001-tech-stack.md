# ADR 0001：技术选型

- 状态：已采纳
- 日期：2026-12-25

## 决定

| 部分 | 选择 |
|---|---|
| 平台 | 第一版只做微信小程序 |
| 小程序 | 原生小程序 + TypeScript + Sass |
| 播放 | 微信官方短剧播放器插件 `wx94a6522b1d640c3b` |
| 付费 | 微信虚拟支付（安卓、iOS 全终端） |
| 后端 | Go 1.27 + Gin 1.12 |
| 数据库 | Dgraph v25（客户端 dgo v250）+ Redis（go-redis v9） |
| 接口契约 | OpenAPI 3（`api/openapi.yaml`），两端代码由它生成 |
| 部署 | Docker Compose 自部署，Caddy 负责 HTTPS |
| 管理后台 | 第一版不做 |
| 许可证 | Apache-2.0 |

## 原因

- **原生小程序而不是 uni-app / Taro**：与官方播放器插件、虚拟支付、分包等能力贴合最紧，性能和动效上限最高。第一版只做微信，用不上跨端。
- **TypeScript 而不是 JS**：项目由 AI 全权协作开发。TS 让 AI 能用 `tsc` 在几秒内自查错误，不必每次都打开开发者工具；接口类型从 OpenAPI 生成，后端改字段时前端编译直接报错。
- **不用 Flutter（MPFlutter）**：用 canvas 渲染整个界面，接不上官方播放器插件和充值弹窗组件；商用需要付费授权，与 Apache-2.0 开源冲突。
- **Go + Gin + Dgraph + Redis**：Go 并发与内存开销低（小规格机器也能稳定运行），搭配成熟的 Dgraph schema 步骤化迁移、事务冲突重试封装与 Redis 会话/缓存管理，运维路径清晰。
- **OpenAPI 契约优先**：后端是 Go、前端是 TS，没法直接共享类型。用一份 OpenAPI 文档作为唯一来源，Go 用 oapi-codegen、TS 用 openapi-typescript 生成代码，改接口时只需改一处。
- **Docker 自部署而不是微信云开发**：开源项目要让团队能部署到任意服务器，不绑定特定云厂商。

## 放弃的方案

- 后端用 TypeScript（NestJS）：虽然可以全栈一种语言，但内存占用与静态二进制部署体验不如 Go。
- 传统关系型数据库（MySQL）：普及度高，但本项目采用 Dgraph 统一承载剧目图谱与用户关系，并通过 Compose 做到一键启动。

## 后果

- 后端和前端是两种语言，必须坚持契约优先，否则两边容易对不上。
- Dgraph 对部分开源用户比 MySQL 陌生，因此必须提供开箱即用的 `deploy/docker-compose.yml`、内存演示模式和详尽部署手册。
