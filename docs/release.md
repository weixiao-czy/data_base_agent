## v3.0.0 · 接着上次的研究，继续读下去

从 v2.6.0 升级后，打开原来的文献库，选中上次收藏的论文，就可以继续对比摘要、追踪引文。已有的检索历史、模型设置和 MCP 工具配置都可以沿用。

![文献检索 Agent 研究工作台](https://raw.githubusercontent.com/weixiao-czy/LiteratureAgent/v3.0.0/docs/images/workspace.png)

### 这次重构了什么

- **检索与去重**　标题和 DOI 的处理规则集中维护。检索排序、跨来源合并和摘要补全各自独立，方便核对结果。
- **桌面任务**　检索、论文解读、引文查询和 Idea 分析共用同一套取消与清理逻辑，保留各自的超时设置。
- **导出与集成**　整理了 TXT、JSON 和 BibTeX 导出逻辑。仍然只需一个 EXE，启动时加上 `--mcp` 即可使用原有的 10 个工具。

### 如何升级

使用 v2.5.0 或 v2.6.0 的读者，可以在 **设置** 中选择 **下载更新**，通过校验后点击 **重启并更新**。首次使用请下载下方的 **LiteratureSearchAgent.exe**，放到可写目录中运行。支持 Windows x64，需要 WebView2。

[使用说明](https://github.com/weixiao-czy/LiteratureAgent/blob/v3.0.0/docs/native.md) · [完整代码变更](https://github.com/weixiao-czy/LiteratureAgent/compare/v2.6.0...v3.0.0)
