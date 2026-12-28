# 参与贡献

欢迎提交 Issue 和 Pull Request。本项目主要由 AI 编码助手开发，人和 AI 遵守同一套规则。

## 开始之前

1. 读 [AGENTS.md](AGENTS.md)：目录地图、工作方式和硬性规则。
2. 读 `docs/adr/`：已经做出的技术决策。想推翻某个决策，请先开 Issue 讨论，或提交新的 ADR。
3. 本地环境见 [docs/runbooks/local-dev.md](docs/runbooks/local-dev.md)。

## 提交流程

1. 新功能先在 `docs/specs/` 写规格；改接口先改 `api/openapi.yaml`，再运行 `scripts/gen-api.sh`。
2. 一个 PR 只做一件事。
3. 提交前运行 `scripts/verify.sh`，必须全部通过。CI 会再跑一遍。
4. 涉及小程序界面的 PR，请附上截图。

## 用 AI 写的代码

可以，并且鼓励。提交者需要对 AI 生成的代码负责：确认它符合规格、通过验证、没有带入密钥或来源不明的代码。

## 许可证

提交即表示你同意你的贡献以 [Apache-2.0](LICENSE) 许可证发布。
