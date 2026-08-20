# 架构决策记录

- [0001：使用 Go 和 Bubble Tea 构建主执行器](./0001-use-go-and-bubble-tea-for-the-orchestrator.md)
- [0002：采用模块、平台适配器、配置资产和验证结构](./0002-use-modules-platform-adapters-assets-and-verification.md)
- [0003：使用 sudo 凭据缓存而不保存密码](./0003-use-sudo-credential-cache-without-storing-passwords.md)
- [0004：外部模块默认固定到验证过的提交](./0004-pin-external-modules-by-default.md)

新的 ADR 只记录难以逆转、存在真实取舍且未来维护者可能不理解原因的决定。一般实现细节写入主题文档，不为每个小选择创建 ADR。
