# 安全问题报告

本项目涉及微信登录、加密剧集解锁与虚拟支付，安全问题请**不要**公开提交 Issue。

请通过以下任一私密渠道反馈，说明影响范围与复现步骤，我们会尽快确认并修复：

- GitHub Security Advisories：[报告漏洞](https://github.com/TeHeal/wechat-duanju/security/advisories/new)
- 安全与维护联系邮箱：`yikai@oheal.net`

## 部署者须知

- AppSecret、虚拟支付 AppKey、JWT 密钥、数据库密码只放在服务器本地配置（`deploy/.env` / `server/config.yaml`）或环境变量里，绝不提交到仓库，也不要写进小程序代码。
- 剧集是否解锁、余额和会员状态只能由后端判断；播放器解锁数据必须按微信要求加密下发。
- 发现密钥泄露时，立即在微信公众平台重置对应密钥并轮换 `JWT_SECRET`。
