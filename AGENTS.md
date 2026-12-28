# AGENTS.md — 给 AI 的项目总说明

> 本文件是所有 AI 编码助手（Claude Code、Codex、Cursor 等）的入口说明。人类读者请看 `README.md`。
> 子目录里还有各自的 `AGENTS.md`，进入那个目录工作时一并遵守，子目录规则优先。

## 项目是什么

开源（Apache-2.0）的**微信短剧小程序**全套方案：原生微信小程序 + Go 后端。
播放使用微信官方短剧播放器插件，付费使用微信虚拟支付，剧目来自微信媒资管理。

## 最终目标

**先读 `docs/product/goal.md`**：最终目标、验收标准、里程碑和当前进度都在那里。本项目按目标驱动推进——AI 按里程碑顺序自主决策和实现，用户只做验收和"需要人来做的事"。完成一个里程碑就更新那里的状态表。

## 目录地图

| 路径 | 内容 | 说明文件 |
|---|---|---|
| `api/openapi.yaml` | **前后端接口契约，唯一来源** | — |
| `server/` | Go 1.27 + Gin 后端，Dgraph + Redis | `server/AGENTS.md` |
| `miniprogram/` | 原生微信小程序 + TypeScript | `miniprogram/AGENTS.md` |
| `dashboard/` | 未来的管理后台（暂未开始） | `dashboard/README.md` |
| `deploy/` | Docker Compose（演示 / 开发 / 生产 / 无 Caddy 反代）、Caddy、Nginx 模板 | `deploy/README.md` |
| `scripts/` | 一键验证、代码生成、生产部署初始化、小程序配置、开发者工具控制脚本 | 每个脚本开头有用法注释 |
| `skills/` | 面向用户 AI 智能体的部署与安全二开技能文档（`SKILL.md`） | `skills/deploy-wechat-duanju/SKILL.md` |
| `docs/adr/` | 架构决策记录：**为什么**这样选，已定的事不要重新讨论 | 0001 选型、0002 仓库结构、0003 共用数据库 |
| `docs/product/` | 产品范围、页面、业务规则、定价（`pricing.md`） | — |
| `docs/specs/` | 单个功能的规格说明（先写规格再写代码） | `docs/specs/README.md` |
| `docs/wechat/` | 微信平台能力要点，按主题分文件 | 先看 `docs/wechat/README.md` 选读 |
| `docs/runbooks/` | 本地环境、部署、排障操作手册 | — |
| `.github/` | CI（每次提交自动跑 `scripts/verify.sh`）、PR 模板 | — |

## 工作方式（必须遵守）

1. **先看规格**：动手前在 `docs/specs/` 找对应规格；没有就先写一份简短规格，再写代码。
2. **契约优先**：改接口先改 `api/openapi.yaml`，再运行 `scripts/gen-api.sh` 重新生成两端代码，最后改实现。
3. **小步提交**：一次只做一件事；单个源文件不超过 600 行，超过就拆分。
4. **完成前必须验证**：运行 `scripts/verify.sh`，全部通过才算完成。涉及小程序界面的改动，还要用开发者工具自动化截图确认效果（见 `miniprogram/AGENTS.md`）。
5. **不确定就查**：微信相关能力以 `docs/wechat/` 和微信官方文档为准，不要凭印象编接口和参数。

## 硬性规则

- **绝不提交密钥**：AppSecret、虚拟支付 AppKey、JWT 密钥、数据库密码只放在本地 `config.yaml` 或环境变量里（已在 `.gitignore`）。仓库里只放 `*.example.*` 占位文件。
- **生成的代码不手改**：路径里带 `gen` 的文件由脚本生成，改源头（`api/openapi.yaml`）后重新生成。
- **钱用整数"分"**：金额、泡泡一律用整数，不用浮点数。
- **前端不做权限判断**：哪一集能看、余额够不够，只由后端判断；前端只负责展示。
- **Dgraph schema 只通过 schema 步骤变更**：见 `server/AGENTS.md`。
- 代码标识符用英文；注释、文档、提交说明用中文。

## 一键命令

```bash
scripts/verify.sh        # 全部检查：Go 格式/静态检查/测试 + 小程序类型检查/代码检查
scripts/gen-api.sh       # 由 api/openapi.yaml 生成 Go 接口代码和小程序 TS 类型
scripts/preview.sh       # 生成真机预览二维码（开发版连本机局域网后端）
scripts/release-check.sh # 上线前自检（提审清单见 docs/runbooks/release-checklist.md）
```

在 Windows 上用 Git Bash 运行这些脚本（本机没有 make）。

## 需要人来做的事

以下操作 AI 做不了或不应该代做，遇到时停下来请用户处理：
- 微信扫码：登录开发者工具、真机预览。
- 在微信公众平台同意协议、开通能力（虚拟支付、插件等）。
- 提供或轮换任何密钥。
- 发布正式版、提交审核。
