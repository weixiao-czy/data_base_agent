## Windows x64 桌面版与独立 MCP 服务

下载下方的 **LiteratureAgent-windows-x64.zip**，解压到可写目录，双击 **LiteratureSearchAgent.exe**。使用系统 WebView2，无需安装 Python。原有 Python 桌面和命令行入口保留在源码中。

- 重新设计研究工作台、对话动效、检索结果和导航。保留需求澄清、检索翻译卡、地图导入和导出。
- 个人文献库支持收藏、标签、阅读状态、笔记和可恢复移除。在设置中可直接打开本机存储目录。
- 可视化双向引文网络，支持从任一节点继续追踪。公开数据源每侧最多返回 10 篇，可能因限流而缺失。
- 可基于 1–6 篇摘要生成 AI 证据矩阵并核对引句。仅在点击 AI 解读时向已配置的模型提交解读材料，可能产生费用。结果需人工复核，未读取全文。无密钥也可本地对照摘要。
- **literature-mcp.exe** 提供六个 stdio 工具，涵盖澄清、计划、检索、地图、引文和摘要对比。桌面侧栏可复制配置，包内附工具模式和示例。服务不读取本机文献库或桌面密钥。

升级前建议备份 `%USERPROFILE%\.databaseagent`。个人配置、文献与对话未加密。Windows 程序未进行 Authenticode 签名，可用随附的 `.sha256` 比对压缩包，再按包内 `SHA256SUMS` 核验各文件。

[详细说明与 MCP 参数](https://github.com/weixiao-czy/data_base_agent/blob/v2.0.0/docs/native.md)
