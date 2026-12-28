# ADR 0003：多项目共用 Dgraph 和 Redis 时的隔离规范

- 状态：已采纳
- 日期：2026-12-25

## 背景

默认情况下，本地开发通过 `deploy/docker-compose.yml` 启动独立的 Dgraph 和 Redis，或使用 `APP_APP_STORE=memory` 内存模式调试。
当团队在开发/测试环境中需要让本项目与其他服务共用同一套 Dgraph（开启 ACL 和多租户）与 Redis 实例时，必须有严格的隔离约定，防止数据串扰和误删。

## 决定

共用数据库实例时，必须按以下规则隔离：

| 组件 | 隔离方式 |
|---|---|
| Dgraph | 为本项目分配独立的 **namespace** 与专属账号。后端只使用该账号登录，**禁止**在应用配置里使用 `groot` 超级管理员账号 |
| Redis | 使用独立的 **DB 编号**（或独立 ACL 用户），所有 key 统一以 `dj:` 开头 |

连接地址和账号密码只写在本地 `server/config.yaml` 或环境变量里，不提交到仓库。

## 原因

- namespace 隔离后，本项目的 schema 和数据与其他项目完全分开：字段名不会冲突，开发中的误操作也不会影响其他服务。
- Redis 独立 DB 编号加 `dj:` 前缀，避免缓存、锁和会话互相覆盖。

## 后果

- 代码里**禁止**任何跨 namespace 操作，也禁止调用 `DropAll`、`FLUSHDB`、`FLUSHALL`、`KEYS *` 这类全局或阻塞命令。
- 生产环境推荐使用 `deploy/docker-compose.prod.yml` 独立部署并开启 `--limit "disallow-drop=true"`。
