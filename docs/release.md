## 这次，带着一个问题来试试

打开 **引文网络**，输入 `1706.03762`。从 *Attention Is All You Need* 出发，看看它引用了谁，也看看谁把它的想法带到了另一个领域。

![深色模式下的引文网络](https://raw.githubusercontent.com/weixiao-czy/data_base_agent/v2.1.0/docs/images/citations.png)

### v2.1.0 有哪些变化？

- **新的研究工作台**。浅色、深色随时切换，侧栏可以收起。用 `Ctrl K` 找旧对话，用 `Ctrl N` 开新题。输入框、切换动画和按钮反馈也重新打磨过。
- **文献地图跟随外观**。重新打开地图或改变窗口大小后，导图会按可见区域重新居中。
- **设置说清楚了密钥从哪来**。没有密钥时，澄清和规划使用本地规则，公共检索可以直接联网。设置中会分别显示模型和 SciMaster 的配置状态。
- **源码更轻**。Windows x64 安装 Go 1.26+ 后，执行 `go run ./tools/build` 即可生成桌面和 MCP 两个程序。

### 下载与升级

下载 **LiteratureAgent-windows-x64.zip**，解压到可写目录，双击 **LiteratureSearchAgent.exe**。桌面使用系统 WebView2。给外部 Agent 用的 **literature-mcp.exe** 也在包内，打开侧栏「外部 Agent」即可复制配置。

发布包不附带密钥。升级前建议备份 `%USERPROFILE%\.databaseagent`，新版会沿用本机配置、对话与收藏。配置文件中的密钥以明文保存，请勿分享。使用 AI 解读时，模型会收到论文标题、摘要和问题，可能产生费用。

Windows 程序未做 Authenticode 签名，可用随附的 `.sha256` 核验 ZIP，再按包内 `SHA256SUMS` 校验各文件。

[使用手册与 MCP 参数](https://github.com/weixiao-czy/data_base_agent/blob/v2.1.0/docs/native.md) · [完整变更](https://github.com/weixiao-czy/data_base_agent/compare/v2.0.0...v2.1.0)
